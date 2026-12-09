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

// ListingChecker は出品内容が出品禁止物に当たるかを判定する。
type ListingChecker interface {
	CheckListing(ctx context.Context, title, description string, image *model.Image) ListingCheck
}

type ItemService struct {
	items   ItemStore
	checker ListingChecker // nil なら審査しない
}

func NewItemService(items ItemStore, checker ListingChecker) *ItemService {
	return &ItemService{items: items, checker: checker}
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

	image, err := validateImage(in.Image)
	if err != nil {
		return nil, err
	}

	if s.checker != nil {
		if check := s.checker.CheckListing(ctx, title, description, image); check.Prohibited {
			return nil, &ValidationError{Message: "この商品は出品できません: " + check.Reason}
		}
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

// validateImage は画像の大きさと形式を確かめる。data が空なら nil を返す。
func validateImage(data []byte) (*model.Image, error) {
	if len(data) == 0 {
		return nil, nil
	}
	if len(data) > MaxImageBytes {
		return nil, &ValidationError{Message: "画像は5MB以内にしてください"}
	}
	// 申告された Content-Type は信用せず、中身から形式を判定する
	contentType := http.DetectContentType(data)
	if !allowedImageTypes[contentType] {
		return nil, &ValidationError{Message: "画像は JPEG・PNG・WebP のいずれかにしてください"}
	}
	return &model.Image{ContentType: contentType, Data: data}, nil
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
