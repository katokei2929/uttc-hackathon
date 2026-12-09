package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/keigo/uttc-hackathon/backend/internal/model"
)

// fakeConversations はメモリ上の ConversationStore。会話は1つだけ持つ。
type fakeConversations struct {
	ConversationStore // 使わないメソッドは呼ばれたら panic する
	conversation      *model.Conversation
	messages          []model.Message
}

func (f *fakeConversations) FindOrCreate(_ context.Context, itemID, buyerID int64) (int64, error) {
	if f.conversation == nil {
		f.conversation = &model.Conversation{
			ID:    1,
			Item:  model.Item{ID: itemID, Seller: model.UserSummary{ID: seller.ID}},
			Buyer: model.UserSummary{ID: buyerID},
		}
	}
	return f.conversation.ID, nil
}

func (f *fakeConversations) FindByID(_ context.Context, id int64) (*model.Conversation, error) {
	if f.conversation == nil || f.conversation.ID != id {
		return nil, model.ErrNotFound
	}
	return f.conversation, nil
}

func (f *fakeConversations) ListMessages(_ context.Context, _, afterID int64, _ int) ([]model.Message, error) {
	var out []model.Message
	for _, m := range f.messages {
		if m.ID > afterID {
			out = append(out, m)
		}
	}
	return out, nil
}

func (f *fakeConversations) AddMessage(_ context.Context, _, senderID int64, body string) (*model.Message, error) {
	m := model.Message{ID: int64(len(f.messages) + 1), SenderID: senderID, Body: body}
	f.messages = append(f.messages, m)
	return &m, nil
}

// fakeItemFinder は seller が出品した商品(ID 10)だけを知っている。
type fakeItemFinder struct{}

func (fakeItemFinder) FindByID(_ context.Context, id int64) (*model.Item, error) {
	if id != 10 {
		return nil, model.ErrNotFound
	}
	return &model.Item{ID: 10, Seller: model.UserSummary{ID: seller.ID}}, nil
}

var (
	buyer    = &model.User{ID: 8, DisplayName: "購入希望者"}
	stranger = &model.User{ID: 9, DisplayName: "第三者"}
)

func newConversationService() (*ConversationService, *fakeConversations) {
	store := &fakeConversations{}
	return NewConversationService(store, fakeItemFinder{}), store
}

func TestStartConversation(t *testing.T) {
	svc, _ := newConversationService()
	ctx := context.Background()

	first, err := svc.Start(ctx, buyer, 10)
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	second, err := svc.Start(ctx, buyer, 10)
	if err != nil {
		t.Fatalf("Start again: %v", err)
	}
	if first.ID != second.ID {
		t.Errorf("Start created a second conversation: %d and %d", first.ID, second.ID)
	}

	if _, err := svc.Start(ctx, seller, 10); !errors.Is(err, model.ErrOwnItem) {
		t.Errorf("own item: got %v, want ErrOwnItem", err)
	}
	if _, err := svc.Start(ctx, buyer, 999); !errors.Is(err, model.ErrNotFound) {
		t.Errorf("unknown item: got %v, want ErrNotFound", err)
	}
}

func TestConversationIsVisibleOnlyToParticipants(t *testing.T) {
	svc, store := newConversationService()
	ctx := context.Background()

	conversation, err := svc.Start(ctx, buyer, 10)
	if err != nil {
		t.Fatal(err)
	}

	for _, user := range []*model.User{buyer, seller} {
		if _, err := svc.Send(ctx, user, conversation.ID, "こんにちは"); err != nil {
			t.Errorf("%s: Send: %v", user.DisplayName, err)
		}
		if _, err := svc.Messages(ctx, user, conversation.ID, 0); err != nil {
			t.Errorf("%s: Messages: %v", user.DisplayName, err)
		}
	}

	if _, err := svc.Get(ctx, stranger, conversation.ID); !errors.Is(err, model.ErrNotFound) {
		t.Errorf("Get: got %v, want ErrNotFound", err)
	}
	if _, err := svc.Messages(ctx, stranger, conversation.ID, 0); !errors.Is(err, model.ErrNotFound) {
		t.Errorf("Messages: got %v, want ErrNotFound", err)
	}
	if _, err := svc.Send(ctx, stranger, conversation.ID, "割り込み"); !errors.Is(err, model.ErrNotFound) {
		t.Errorf("Send: got %v, want ErrNotFound", err)
	}
	if len(store.messages) != 2 {
		t.Errorf("stored %d messages, want 2", len(store.messages))
	}
}

func TestMessagesAfter(t *testing.T) {
	svc, _ := newConversationService()
	ctx := context.Background()

	conversation, err := svc.Start(ctx, buyer, 10)
	if err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{"1通目", "2通目", "3通目"} {
		if _, err := svc.Send(ctx, buyer, conversation.ID, body); err != nil {
			t.Fatal(err)
		}
	}

	got, err := svc.Messages(ctx, seller, conversation.ID, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Body != "2通目" {
		t.Errorf("Messages(after=1) = %+v, want the 2nd and 3rd messages", got)
	}
}

func TestSendValidation(t *testing.T) {
	svc, store := newConversationService()
	ctx := context.Background()

	conversation, err := svc.Start(ctx, buyer, 10)
	if err != nil {
		t.Fatal(err)
	}

	for name, body := range map[string]string{
		"blank":    "  \n ",
		"too long": strings.Repeat("あ", 1001),
	} {
		t.Run(name, func(t *testing.T) {
			_, err := svc.Send(ctx, buyer, conversation.ID, body)
			var invalid *ValidationError
			if !errors.As(err, &invalid) {
				t.Errorf("got %v, want ValidationError", err)
			}
		})
	}
	if len(store.messages) != 0 {
		t.Errorf("invalid messages were stored: %+v", store.messages)
	}
}
