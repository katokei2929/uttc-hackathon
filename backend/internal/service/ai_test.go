package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/keigo/uttc-hackathon/backend/internal/model"
)

// fakeGenerator は決めた応答を返し、受け取った依頼を覚えておく Generator。
type fakeGenerator struct {
	response any
	err      error
	requests []GenerateRequest
}

func (f *fakeGenerator) GenerateJSON(_ context.Context, req GenerateRequest, out any) error {
	f.requests = append(f.requests, req)
	if f.err != nil {
		return f.err
	}
	data, err := json.Marshal(f.response)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, out)
}

func TestDraftListing(t *testing.T) {
	gen := &fakeGenerator{response: ListingDraft{
		Title: " 一眼レフカメラ ", Description: "美品です。", SuggestedPrice: 50, PriceReason: "相場より",
	}}
	svc := NewAIService(gen, nil)

	draft, err := svc.DraftListing(context.Background(), "カメラ", "傷あり", pngBytes)
	if err != nil {
		t.Fatalf("DraftListing: %v", err)
	}
	if draft.Title != "一眼レフカメラ" {
		t.Errorf("title = %q, want it trimmed", draft.Title)
	}
	if draft.SuggestedPrice != MinPrice {
		t.Errorf("suggestedPrice = %d, want it raised to the minimum %d", draft.SuggestedPrice, MinPrice)
	}

	req := gen.requests[0]
	if !strings.Contains(req.Prompt, "カメラ") || !strings.Contains(req.Prompt, "傷あり") {
		t.Errorf("prompt does not include the seller's input: %q", req.Prompt)
	}
	if req.Image == nil || req.Image.ContentType != "image/png" {
		t.Errorf("image was not passed to the generator: %+v", req.Image)
	}
}

func TestDraftListingValidation(t *testing.T) {
	gen := &fakeGenerator{response: ListingDraft{}}
	svc := NewAIService(gen, nil)

	cases := map[string]struct {
		title string
		image []byte
	}{
		"no title and no image": {"  ", nil},
		"not an image":          {"カメラ", []byte("plain text")},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := svc.DraftListing(context.Background(), tc.title, "", tc.image)
			var invalid *ValidationError
			if !errors.As(err, &invalid) {
				t.Errorf("got %v, want ValidationError", err)
			}
		})
	}
	if len(gen.requests) != 0 {
		t.Error("the generator must not be called for invalid input")
	}
}

func TestAIUnavailable(t *testing.T) {
	ctx := context.Background()

	t.Run("not configured", func(t *testing.T) {
		svc := NewAIService(nil, nil)
		if svc.Enabled() {
			t.Error("Enabled() = true without a generator")
		}
		if _, err := svc.DraftListing(ctx, "カメラ", "", nil); !errors.Is(err, ErrAIUnavailable) {
			t.Errorf("DraftListing: got %v, want ErrAIUnavailable", err)
		}
		if _, err := svc.SuggestReply(ctx, buyer, 1); !errors.Is(err, ErrAIUnavailable) {
			t.Errorf("SuggestReply: got %v, want ErrAIUnavailable", err)
		}
	})

	t.Run("generator fails", func(t *testing.T) {
		svc := NewAIService(&fakeGenerator{err: errors.New("quota exceeded")}, nil)
		if _, err := svc.DraftListing(ctx, "カメラ", "", nil); !errors.Is(err, ErrAIUnavailable) {
			t.Errorf("got %v, want ErrAIUnavailable", err)
		}
	})
}

func TestCheckListing(t *testing.T) {
	ctx := context.Background()

	t.Run("prohibited", func(t *testing.T) {
		svc := NewAIService(&fakeGenerator{response: ListingCheck{Prohibited: true, Reason: " "}}, nil)
		check := svc.CheckListing(ctx, "処方薬", "", nil)
		if !check.Prohibited || strings.TrimSpace(check.Reason) == "" {
			t.Errorf("got %+v, want prohibited with a fallback reason", check)
		}
	})

	t.Run("allowed", func(t *testing.T) {
		svc := NewAIService(&fakeGenerator{response: ListingCheck{}}, nil)
		if check := svc.CheckListing(ctx, "マグカップ", "", nil); check.Prohibited {
			t.Errorf("got %+v, want allowed", check)
		}
	})

	// AI の障害で出品が止まらないこと
	t.Run("passes when the AI fails", func(t *testing.T) {
		svc := NewAIService(&fakeGenerator{err: errors.New("timeout")}, nil)
		if check := svc.CheckListing(ctx, "マグカップ", "", nil); check.Prohibited {
			t.Errorf("got %+v, want allowed", check)
		}
	})
}

func TestCreateItemRejectsProhibitedListing(t *testing.T) {
	store := &fakeItems{}
	ai := NewAIService(&fakeGenerator{response: ListingCheck{Prohibited: true, Reason: "医薬品は出品できません"}}, nil)

	_, err := NewItemService(store, ai).Create(context.Background(), seller, CreateItemInput{Title: "処方薬", Price: 1000})
	var invalid *ValidationError
	if !errors.As(err, &invalid) || !strings.Contains(invalid.Message, "医薬品は出品できません") {
		t.Errorf("got %v, want a ValidationError carrying the reason", err)
	}
	if store.created != nil {
		t.Error("a prohibited item must not be saved")
	}
}

func TestSuggestReply(t *testing.T) {
	ctx := context.Background()
	conversations, _ := newConversationService()
	conversation, err := conversations.Start(ctx, buyer, 10)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conversations.Send(ctx, buyer, conversation.ID, "1000円になりませんか?"); err != nil {
		t.Fatal(err)
	}

	gen := &fakeGenerator{response: ReplySuggestion{Reply: " 1400円でいかがでしょうか。 "}}
	svc := NewAIService(gen, conversations)

	suggestion, err := svc.SuggestReply(ctx, seller, conversation.ID)
	if err != nil {
		t.Fatalf("SuggestReply: %v", err)
	}
	if suggestion.Reply != "1400円でいかがでしょうか。" {
		t.Errorf("reply = %q, want it trimmed", suggestion.Reply)
	}

	prompt := gen.requests[0].Prompt
	if !strings.Contains(prompt, "利用者の立場: 出品者") {
		t.Errorf("prompt does not state the seller's role: %q", prompt)
	}
	if !strings.Contains(prompt, "[相手] 1000円になりませんか?") {
		t.Errorf("prompt does not include the other party's message: %q", prompt)
	}

	// 当事者でない人は、会話の中身を AI 経由でも見られない
	if _, err := svc.SuggestReply(ctx, stranger, conversation.ID); !errors.Is(err, model.ErrNotFound) {
		t.Errorf("stranger: got %v, want ErrNotFound", err)
	}
	if len(gen.requests) != 1 {
		t.Errorf("the generator was called %d times, want 1", len(gen.requests))
	}
}
