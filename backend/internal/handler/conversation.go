package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/keigo/uttc-hackathon/backend/internal/model"
	"github.com/keigo/uttc-hackathon/backend/internal/service"
)

// startConversation は商品の出品者との会話を返す。無ければ作る。
func (h *Handler) startConversation(w http.ResponseWriter, r *http.Request) {
	itemID, ok := pathID(w, r)
	if !ok {
		return
	}
	conversation, err := h.conversations.Start(r.Context(), currentUser(r), itemID)
	switch {
	case errors.Is(err, model.ErrNotFound):
		writeError(w, http.StatusNotFound, "商品が見つかりません")
	case errors.Is(err, model.ErrOwnItem):
		writeError(w, http.StatusForbidden, "自分が出品した商品には問い合わせできません")
	case err != nil:
		internalError(w, r, err)
	default:
		writeJSON(w, http.StatusOK, conversation)
	}
}

func (h *Handler) listConversations(w http.ResponseWriter, r *http.Request) {
	conversations, err := h.conversations.List(r.Context(), currentUser(r))
	if err != nil {
		internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"conversations": conversations})
}

func (h *Handler) getConversation(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	conversation, err := h.conversations.Get(r.Context(), currentUser(r), id)
	switch {
	case errors.Is(err, model.ErrNotFound):
		writeError(w, http.StatusNotFound, "会話が見つかりません")
	case err != nil:
		internalError(w, r, err)
	default:
		writeJSON(w, http.StatusOK, conversation)
	}
}

// listMessages は ?after=<メッセージID> より後のメッセージを返す。画面はこれを定期的に呼んで新着を取る。
func (h *Handler) listMessages(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var after int64
	if v := r.URL.Query().Get("after"); v != "" {
		var err error
		if after, err = strconv.ParseInt(v, 10, 64); err != nil || after < 0 {
			writeError(w, http.StatusBadRequest, "after の指定が正しくありません")
			return
		}
	}

	messages, err := h.conversations.Messages(r.Context(), currentUser(r), id, after)
	switch {
	case errors.Is(err, model.ErrNotFound):
		writeError(w, http.StatusNotFound, "会話が見つかりません")
	case err != nil:
		internalError(w, r, err)
	default:
		writeJSON(w, http.StatusOK, map[string]any{"messages": messages})
	}
}

type sendMessageRequest struct {
	Body string `json:"body"`
}

func (h *Handler) sendMessage(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req sendMessageRequest
	if !decodeJSON(w, r, &req) {
		return
	}

	message, err := h.conversations.Send(r.Context(), currentUser(r), id, req.Body)
	var invalid *service.ValidationError
	switch {
	case errors.As(err, &invalid):
		writeError(w, http.StatusBadRequest, invalid.Message)
	case errors.Is(err, model.ErrNotFound):
		writeError(w, http.StatusNotFound, "会話が見つかりません")
	case err != nil:
		internalError(w, r, err)
	default:
		writeJSON(w, http.StatusCreated, message)
	}
}
