package service

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/keigo/uttc-hackathon/backend/internal/model"
)

const (
	maxMessageLen     = 1000
	conversationLimit = 100
	messageLimit      = 500
)

// ConversationStore は ConversationService が必要とする永続化の操作。
type ConversationStore interface {
	FindOrCreate(ctx context.Context, itemID, buyerID int64) (int64, error)
	FindByID(ctx context.Context, id int64) (*model.Conversation, error)
	ListByUser(ctx context.Context, userID int64, limit int) ([]model.Conversation, error)
	ListMessages(ctx context.Context, conversationID, afterID int64, limit int) ([]model.Message, error)
	AddMessage(ctx context.Context, conversationID, senderID int64, body string) (*model.Message, error)
}

// ItemFinder は会話の対象になる商品を調べる操作。
type ItemFinder interface {
	FindByID(ctx context.Context, id int64) (*model.Item, error)
}

type ConversationService struct {
	conversations ConversationStore
	items         ItemFinder
}

func NewConversationService(conversations ConversationStore, items ItemFinder) *ConversationService {
	return &ConversationService{conversations: conversations, items: items}
}

// Start は user が商品の出品者に問い合わせる会話を返す。無ければ作る。
// 自分の商品には問い合わせられない(model.ErrOwnItem)。
func (s *ConversationService) Start(ctx context.Context, user *model.User, itemID int64) (*model.Conversation, error) {
	item, err := s.items.FindByID(ctx, itemID)
	if err != nil {
		return nil, err
	}
	if item.Seller.ID == user.ID {
		return nil, model.ErrOwnItem
	}

	id, err := s.conversations.FindOrCreate(ctx, itemID, user.ID)
	if err != nil {
		return nil, err
	}
	return s.conversations.FindByID(ctx, id)
}

func (s *ConversationService) List(ctx context.Context, user *model.User) ([]model.Conversation, error) {
	return s.conversations.ListByUser(ctx, user.ID, conversationLimit)
}

// Get は user が当事者の会話を返す。
// 当事者でなければ、会話があること自体を知らせないよう model.ErrNotFound を返す。
func (s *ConversationService) Get(ctx context.Context, user *model.User, id int64) (*model.Conversation, error) {
	c, err := s.conversations.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if !c.HasParticipant(user.ID) {
		return nil, model.ErrNotFound
	}
	return c, nil
}

// Messages は afterID より後のメッセージを古い順に返す。
func (s *ConversationService) Messages(ctx context.Context, user *model.User, conversationID, afterID int64) ([]model.Message, error) {
	if _, err := s.Get(ctx, user, conversationID); err != nil {
		return nil, err
	}
	return s.conversations.ListMessages(ctx, conversationID, afterID, messageLimit)
}

func (s *ConversationService) Send(ctx context.Context, user *model.User, conversationID int64, body string) (*model.Message, error) {
	body = strings.TrimSpace(body)
	if body == "" {
		return nil, &ValidationError{Message: "メッセージを入力してください"}
	}
	if utf8.RuneCountInString(body) > maxMessageLen {
		return nil, &ValidationError{Message: fmt.Sprintf("メッセージは%d文字以内にしてください", maxMessageLen)}
	}

	if _, err := s.Get(ctx, user, conversationID); err != nil {
		return nil, err
	}
	return s.conversations.AddMessage(ctx, conversationID, user.ID, body)
}
