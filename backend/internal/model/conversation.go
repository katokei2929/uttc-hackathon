package model

import "time"

// Conversation は、ある商品についての問い合わせた人(Buyer)と出品者(Item.Seller)のやり取り。
type Conversation struct {
	ID          int64       `json:"id"`
	Item        Item        `json:"item"`
	Buyer       UserSummary `json:"buyer"`
	LastMessage string      `json:"lastMessage"` // まだ無ければ空文字
	UpdatedAt   time.Time   `json:"updatedAt"`
}

// HasParticipant は userID がこの会話の当事者かを返す。
func (c *Conversation) HasParticipant(userID int64) bool {
	return userID == c.Buyer.ID || userID == c.Item.Seller.ID
}

type Message struct {
	ID        int64     `json:"id"`
	SenderID  int64     `json:"senderId"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"createdAt"`
}
