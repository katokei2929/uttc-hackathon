package model

import (
	"errors"
	"time"
)

var (
	ErrSoldOut = errors.New("item is sold out")
	ErrOwnItem = errors.New("cannot purchase own item")
)

type ItemStatus string

const (
	ItemOnSale ItemStatus = "on_sale"
	ItemSold   ItemStatus = "sold"
)

// UserSummary は他の利用者に見せてよい範囲の利用者情報。
type UserSummary struct {
	ID          int64  `json:"id"`
	DisplayName string `json:"displayName"`
}

type Item struct {
	ID          int64       `json:"id"`
	Title       string      `json:"title"`
	Description string      `json:"description"`
	Price       int         `json:"price"`
	Status      ItemStatus  `json:"status"`
	HasImage    bool        `json:"hasImage"` // 画像は GET /api/items/{id}/image で取得する
	LikeCount   int         `json:"likeCount"`
	LikedByMe   bool        `json:"likedByMe"` // 商品の詳細といいねの応答でだけ設定する。一覧では常に false
	Seller      UserSummary `json:"seller"`
	CreatedAt   time.Time   `json:"createdAt"`
}

type Image struct {
	ContentType string
	Data        []byte
}

type Purchase struct {
	ID          int64     `json:"id"`
	Item        Item      `json:"item"`
	Price       int       `json:"price"`
	PurchasedAt time.Time `json:"purchasedAt"`
}
