package handler

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"

	"github.com/keigo/uttc-hackathon/backend/internal/model"
	"github.com/keigo/uttc-hackathon/backend/internal/service"
)

type contextKey struct{}

var userKey contextKey

// requireAuth は Authorization: Bearer <token> を検証し、利用者をコンテキストに載せる。
func (h *Handler) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || token == "" {
			writeError(w, http.StatusUnauthorized, "ログインが必要です")
			return
		}

		user, err := h.auth.Authenticate(r.Context(), token)
		if errors.Is(err, service.ErrInvalidToken) {
			writeError(w, http.StatusUnauthorized, "ログインの有効期限が切れました。もう一度ログインしてください")
			return
		}
		if err != nil {
			internalError(w, r, err)
			return
		}

		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userKey, user)))
	})
}

// optionalAuth は、有効なトークンがあれば利用者をコンテキストに載せる。
// トークンが無い・無効でも止めずに、未ログインとして通す。ログインなしで見られる画面用。
func (h *Handler) optionalAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer "); ok && token != "" {
			if user, err := h.auth.Authenticate(r.Context(), token); err == nil {
				r = r.WithContext(context.WithValue(r.Context(), userKey, user))
			}
		}
		next.ServeHTTP(w, r)
	})
}

// currentUser は requireAuth を通過したリクエストの利用者を返す。
func currentUser(r *http.Request) *model.User {
	return r.Context().Value(userKey).(*model.User)
}

// optionalUser は optionalAuth を通過したリクエストの利用者を返す。未ログインなら nil。
func optionalUser(r *http.Request) *model.User {
	user, _ := r.Context().Value(userKey).(*model.User)
	return user
}

// CORS は許可したオリジンからのリクエストにだけ CORS ヘッダーを付ける。
func CORS(allowed []string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && slices.Contains(allowed, origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
