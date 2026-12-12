package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/keigo/uttc-hackathon/backend/internal/model"
)

// 会話を読むクエリの共通部分。商品の列は item.go の定義を使う。
const (
	conversationColumns = `c.id, c.updated_at, b.id, b.display_name,
		COALESCE((SELECT m.body FROM messages m WHERE m.conversation_id = c.id ORDER BY m.id DESC LIMIT 1), ''), ` +
		itemColumns
	conversationFrom = ` FROM conversations c JOIN items i ON i.id = c.item_id` + itemJoins +
		` JOIN users b ON b.id = c.buyer_id`
)

type ConversationRepository struct {
	db *sql.DB
}

func NewConversationRepository(db *sql.DB) *ConversationRepository {
	return &ConversationRepository{db: db}
}

// FindOrCreate は商品と問い合わせた人の組に対応する会話の ID を返す。無ければ作る。
func (r *ConversationRepository) FindOrCreate(ctx context.Context, itemID, buyerID int64) (int64, error) {
	now := time.Now().UTC().Truncate(time.Microsecond)
	// 既にあるときは LAST_INSERT_ID(id) で既存の行の ID を LastInsertId から取れるようにする
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO conversations (item_id, buyer_id, created_at, updated_at) VALUES (?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE id = LAST_INSERT_ID(id)`,
		itemID, buyerID, now, now)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *ConversationRepository) FindByID(ctx context.Context, id int64) (*model.Conversation, error) {
	var c model.Conversation
	err := r.db.QueryRowContext(ctx,
		`SELECT `+conversationColumns+conversationFrom+` WHERE c.id = ?`, id).
		Scan(conversationDest(&c)...)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, model.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

// ListByUser は userID が当事者で、メッセージが1件以上ある会話を、更新の新しい順に返す。
func (r *ConversationRepository) ListByUser(ctx context.Context, userID int64, limit int) ([]model.Conversation, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+conversationColumns+conversationFrom+`
		WHERE (c.buyer_id = ? OR i.seller_id = ?)
		  AND EXISTS (SELECT 1 FROM messages m WHERE m.conversation_id = c.id)
		ORDER BY c.updated_at DESC, c.id DESC LIMIT ?`, userID, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	conversations := []model.Conversation{}
	for rows.Next() {
		var c model.Conversation
		if err := rows.Scan(conversationDest(&c)...); err != nil {
			return nil, err
		}
		conversations = append(conversations, c)
	}
	return conversations, rows.Err()
}

// ListMessages は afterID より後のメッセージを古い順に返す。
func (r *ConversationRepository) ListMessages(ctx context.Context, conversationID, afterID int64, limit int) ([]model.Message, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, sender_id, body, created_at FROM messages
		WHERE conversation_id = ? AND id > ? ORDER BY id LIMIT ?`, conversationID, afterID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	messages := []model.Message{}
	for rows.Next() {
		var m model.Message
		if err := rows.Scan(&m.ID, &m.SenderID, &m.Body, &m.CreatedAt); err != nil {
			return nil, err
		}
		messages = append(messages, m)
	}
	return messages, rows.Err()
}

// AddMessage は会話の更新日時を進め、メッセージを保存する。同じ会話への同時送信は直列に処理される。
func (r *ConversationRepository) AddMessage(ctx context.Context, conversationID, senderID int64, body string) (*model.Message, error) {
	now := time.Now().UTC().Truncate(time.Microsecond)

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback() //nolint:errcheck // Commit 後は何もしない

	// 先に会話の行を更新して排他ロックを取る。
	// メッセージの INSERT を先にすると、外部キーの確認で会話の行に共有ロックがかかり、
	// 同時に送信した2つのトランザクションが互いの排他ロックを待ってデッドロックする。
	if _, err := tx.ExecContext(ctx, `UPDATE conversations SET updated_at = ? WHERE id = ?`, now, conversationID); err != nil {
		return nil, err
	}
	res, err := tx.ExecContext(ctx,
		`INSERT INTO messages (conversation_id, sender_id, body, created_at) VALUES (?, ?, ?, ?)`,
		conversationID, senderID, body, now)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &model.Message{ID: id, SenderID: senderID, Body: body, CreatedAt: now}, nil
}

// conversationDest は conversationColumns の並びに対応する Scan 先を返す。
func conversationDest(c *model.Conversation) []any {
	return append([]any{&c.ID, &c.UpdatedAt, &c.Buyer.ID, &c.Buyer.DisplayName, &c.LastMessage}, itemDest(&c.Item)...)
}
