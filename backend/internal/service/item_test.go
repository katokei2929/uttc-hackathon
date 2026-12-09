package service

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/keigo/uttc-hackathon/backend/internal/model"
	"github.com/keigo/uttc-hackathon/backend/internal/repository"
)

// fakeItems は Create に渡された内容を覚えておくだけの ItemStore。
type fakeItems struct {
	ItemStore // 使わないメソッドは呼ばれたら panic する
	created   *model.Item
	image     *model.Image
}

func (f *fakeItems) Create(_ context.Context, item *model.Item, image *model.Image) error {
	item.ID = 1
	f.created, f.image = item, image
	return nil
}

func (f *fakeItems) List(_ context.Context, _ repository.ItemFilter) ([]model.Item, error) {
	return []model.Item{}, nil
}

var (
	seller = &model.User{ID: 7, DisplayName: "出品者"}
	// http.DetectContentType が PNG と判定する最小限の先頭バイト列
	pngBytes = []byte("\x89PNG\r\n\x1a\n")
)

func TestCreateItem(t *testing.T) {
	store := &fakeItems{}
	svc := NewItemService(store, nil)

	item, err := svc.Create(context.Background(), seller, CreateItemInput{
		Title: "  カメラ  ", Description: " 美品です ", Price: 12000, Image: pngBytes,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if item.Title != "カメラ" || item.Description != "美品です" {
		t.Errorf("input was not trimmed: title=%q description=%q", item.Title, item.Description)
	}
	if item.Seller.ID != seller.ID {
		t.Errorf("seller = %d, want %d", item.Seller.ID, seller.ID)
	}
	if store.image == nil || store.image.ContentType != "image/png" {
		t.Errorf("image content type was not detected: %+v", store.image)
	}
}

func TestCreateItemWithoutImage(t *testing.T) {
	store := &fakeItems{}
	_, err := NewItemService(store, nil).Create(context.Background(), seller, CreateItemInput{Title: "本", Price: 300})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if store.image != nil {
		t.Errorf("image = %+v, want nil", store.image)
	}
}

func TestCreateItemValidation(t *testing.T) {
	valid := CreateItemInput{Title: "カメラ", Description: "美品です", Price: 12000}

	cases := []struct {
		name   string
		mutate func(*CreateItemInput)
	}{
		{"blank title", func(in *CreateItemInput) { in.Title = "   " }},
		{"long title", func(in *CreateItemInput) { in.Title = strings.Repeat("あ", 101) }},
		{"long description", func(in *CreateItemInput) { in.Description = strings.Repeat("あ", 2001) }},
		{"price below minimum", func(in *CreateItemInput) { in.Price = 299 }},
		{"price above maximum", func(in *CreateItemInput) { in.Price = 10_000_000 }},
		{"negative price", func(in *CreateItemInput) { in.Price = -1 }},
		{"not an image", func(in *CreateItemInput) { in.Image = []byte("<html><script>alert(1)</script>") }},
		{"image too large", func(in *CreateItemInput) {
			in.Image = append(bytes.Clone(pngBytes), make([]byte, MaxImageBytes)...)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := &fakeItems{}
			in := valid
			tc.mutate(&in)

			_, err := NewItemService(store, nil).Create(context.Background(), seller, in)
			var invalid *ValidationError
			if !errors.As(err, &invalid) {
				t.Errorf("got %v, want ValidationError", err)
			}
			if store.created != nil {
				t.Error("invalid item must not be saved")
			}
		})
	}
}

func TestListRejectsLongQuery(t *testing.T) {
	_, err := NewItemService(&fakeItems{}, nil).List(context.Background(), strings.Repeat("あ", 101))
	var invalid *ValidationError
	if !errors.As(err, &invalid) {
		t.Errorf("got %v, want ValidationError", err)
	}
}
