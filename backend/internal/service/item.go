package service

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/keigo/uttc-hackathon/backend/internal/model"
	"github.com/keigo/uttc-hackathon/backend/internal/repository"
)

const (
	maxTitleLen       = 100
	maxDescriptionLen = 2000
	MinPrice          = 300
	MaxPrice          = 9_999_999
	MaxImageBytes     = 5 << 20 // 5MB
	listLimit         = 60
	maxQueryLen       = 100
)

// 受け付ける画像形式。値は http.DetectContentType が返す MIME タイプ。
var allowedImageTypes = map[string]bool{
	"image/jpeg": true,
	"image/png":  true,
	"image/webp": true,
}

// ItemStore は ItemService が必要とする永続化の操作。
type ItemStore interface {
	Create(ctx context.Context, item *model.Item, image *model.Image) error
	List(ctx context.Context, f repository.ItemFilter) ([]model.Item, error)
	FindByID(ctx context.Context, id int64) (*model.Item, error)
	FindImage(ctx context.Context, itemID int64) (*model.Image, error)
	Purchase(ctx context.Context, itemID, buyerID int64) error
	ListPurchases(ctx context.Context, buyerID int64, limit int) ([]model.Purchase, error)
}

type ItemService struct {
	items ItemStore
}

func NewItemService(items ItemStore) *ItemService {
	return &ItemService{items: items}
}

type CreateItemInput struct {
	Title       string
	Description string
	Price       int
	Image       []byte // 無ければ nil
}

// Create は seller の商品を出品する。
func (s *ItemService) Create(ctx context.Context, seller *model.User, in CreateItemInput) (*model.Item, error) {
	title := strings.TrimSpace(in.Title)
	description := strings.TrimSpace(in.Description)

	switch {
	case title == "":
		return nil, &ValidationError{Message: "商品名を入力してください"}
	case utf8.RuneCountInString(title) > maxTitleLen:
		return nil, &ValidationError{Message: fmt.Sprintf("商品名は%d文字以内にしてください", maxTitleLen)}
	case utf8.RuneCountInString(description) > maxDescriptionLen:
		return nil, &ValidationError{Message: fmt.Sprintf("商品の説明は%d文字以内にしてください", maxDescriptionLen)}
	case in.Price < MinPrice || in.Price > MaxPrice:
		return nil, &ValidationError{Message: fmt.Sprintf("価格は%d円以上%d円以下にしてください", MinPrice, MaxPrice)}
	}

	var image *model.Image
	if len(in.Image) > 0 {
		if len(in.Image) > MaxImageBytes {
			return nil, &ValidationError{Message: "画像は5MB以内にしてください"}
		}
		// 申告された Content-Type は信用せず、中身から形式を判定する
		contentType := http.DetectContentType(in.Image)
		if !allowedImageTypes[contentType] {
			return nil, &ValidationError{Message: "画像は JPEG・PNG・WebP のいずれかにしてください"}
		}
		image = &model.Image{ContentType: contentType, Data: in.Image}
	}

	item := &model.Item{
		Title:       title,
		Description: description,
		Price:       in.Price,
		Seller:      model.UserSummary{ID: seller.ID, DisplayName: seller.DisplayName},
	}
	if err := s.items.Create(ctx, item, image); err != nil {
		return nil, err
	}
	return item, nil
}

// List は商品を新しい順に返す。query があればタイトルと説明から探す。
func (s *ItemService) List(ctx context.Context, query string) ([]model.Item, error) {
	query = strings.TrimSpace(query)
	if utf8.RuneCountInString(query) > maxQueryLen {
		return nil, &ValidationError{Message: "検索キーワードが長すぎます"}
	}
	return s.items.List(ctx, repository.ItemFilter{Query: query, Limit: listLimit})
}

// ListBySeller は sellerID が出品した商品を新しい順に返す。
func (s *ItemService) ListBySeller(ctx context.Context, sellerID int64) ([]model.Item, error) {
	return s.items.List(ctx, repository.ItemFilter{SellerID: sellerID, Limit: listLimit})
}

func (s *ItemService) Get(ctx context.Context, id int64) (*model.Item, error) {
	return s.items.FindByID(ctx, id)
}

func (s *ItemService) Image(ctx context.Context, itemID int64) (*model.Image, error) {
	return s.items.FindImage(ctx, itemID)
}

// Purchase は buyer として商品を購入し、購入後の商品を返す。
func (s *ItemService) Purchase(ctx context.Context, buyer *model.User, itemID int64) (*model.Item, error) {
	if err := s.items.Purchase(ctx, itemID, buyer.ID); err != nil {
		return nil, err
	}
	return s.items.FindByID(ctx, itemID)
}

func (s *ItemService) ListPurchases(ctx context.Context, buyerID int64) ([]model.Purchase, error) {
	return s.items.ListPurchases(ctx, buyerID, listLimit)
}
