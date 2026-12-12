// Package handler は HTTP エンドポイントを定義する。
package handler

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/keigo/uttc-hackathon/backend/internal/service"
)

const maxBodyBytes = 1 << 20 // 1MB

type Handler struct {
	db            *sql.DB
	auth          *service.AuthService
	items         *service.ItemService
	conversations *service.ConversationService
	ai            *service.AIService
}

func New(db *sql.DB, auth *service.AuthService, items *service.ItemService, conversations *service.ConversationService, ai *service.AIService) *Handler {
	return &Handler{db: db, auth: auth, items: items, conversations: conversations, ai: ai}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /health", h.health)

	mux.HandleFunc("POST /api/auth/signup", h.signup)
	mux.HandleFunc("POST /api/auth/login", h.login)
	mux.Handle("GET /api/me", h.requireAuth(http.HandlerFunc(h.me)))
	mux.Handle("GET /api/me/items", h.requireAuth(http.HandlerFunc(h.listMyItems)))
	mux.Handle("GET /api/me/purchases", h.requireAuth(http.HandlerFunc(h.listMyPurchases)))
	mux.Handle("GET /api/me/likes", h.requireAuth(http.HandlerFunc(h.listMyLikes)))

	// 商品の閲覧はログインなしでできる
	mux.HandleFunc("GET /api/items", h.listItems)
	mux.Handle("GET /api/items/{id}", h.optionalAuth(http.HandlerFunc(h.getItem)))
	mux.HandleFunc("GET /api/items/{id}/image", h.getItemImage)
	mux.Handle("POST /api/items", h.requireAuth(http.HandlerFunc(h.createItem)))
	mux.Handle("POST /api/items/{id}/purchase", h.requireAuth(http.HandlerFunc(h.purchaseItem)))
	// いいねは PUT で付け、DELETE で外す。どちらも繰り返して安全
	mux.Handle("PUT /api/items/{id}/like", h.requireAuth(http.HandlerFunc(h.likeItem)))
	mux.Handle("DELETE /api/items/{id}/like", h.requireAuth(http.HandlerFunc(h.unlikeItem)))

	// DM。会話は商品ごとに、問い合わせた人と出品者の間で1つ
	mux.Handle("POST /api/items/{id}/conversations", h.requireAuth(http.HandlerFunc(h.startConversation)))
	mux.Handle("GET /api/conversations", h.requireAuth(http.HandlerFunc(h.listConversations)))
	mux.Handle("GET /api/conversations/{id}", h.requireAuth(http.HandlerFunc(h.getConversation)))
	mux.Handle("GET /api/conversations/{id}/messages", h.requireAuth(http.HandlerFunc(h.listMessages)))
	mux.Handle("POST /api/conversations/{id}/messages", h.requireAuth(http.HandlerFunc(h.sendMessage)))

	// 生成 AI(Gemini)。課金が発生するのでログインを必須にする
	mux.HandleFunc("GET /api/ai/status", h.aiStatus)
	mux.Handle("POST /api/ai/listing-draft", h.requireAuth(http.HandlerFunc(h.draftListing)))
	mux.Handle("POST /api/conversations/{id}/reply-suggestion", h.requireAuth(http.HandlerFunc(h.suggestReply)))
}

// health はサーバーと DB の疎通を返す。DB に届かない場合は 503。
func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	if err := h.db.PingContext(ctx); err != nil {
		log.Printf("health: db ping: %v", err)
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "ok", "db": "unreachable"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "db": "ok"})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("writeJSON: %v", err)
	}
}

// writeError は {"error": message} を返す。message は利用者に見せる文言。
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// internalError は詳細をログにだけ残し、利用者には一般的な文言を返す。
func internalError(w http.ResponseWriter, r *http.Request, err error) {
	log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
	writeError(w, http.StatusInternalServerError, "サーバーでエラーが発生しました")
}

// decodeJSON はリクエスト本文を dst に読み込む。失敗時はレスポンスを書いて false を返す。
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeError(w, http.StatusRequestEntityTooLarge, "リクエストが大きすぎます")
			return false
		}
		writeError(w, http.StatusBadRequest, "リクエストの形式が正しくありません")
		return false
	}
	return true
}
