package handler

import (
	"errors"
	"net/http"

	"github.com/keigo/uttc-hackathon/backend/internal/model"
	"github.com/keigo/uttc-hackathon/backend/internal/service"
)

const aiUnavailableMessage = "AI機能を現在利用できません。時間をおいて試してください"

// aiStatus は AI 機能が使えるかを返す。画面はこれを見てボタンを出し分ける。
func (h *Handler) aiStatus(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]bool{"enabled": h.ai.Enabled()})
}

// draftListing は multipart/form-data の title, notes と任意の image から、出品内容の案を返す。
func (h *Handler) draftListing(w http.ResponseWriter, r *http.Request) {
	image, ok := parseItemForm(w, r)
	if !ok {
		return
	}
	defer r.MultipartForm.RemoveAll() //nolint:errcheck // 一時ファイルの掃除

	draft, err := h.ai.DraftListing(r.Context(), r.FormValue("title"), r.FormValue("notes"), image)
	var invalid *service.ValidationError
	switch {
	case errors.As(err, &invalid):
		writeError(w, http.StatusBadRequest, invalid.Message)
	case errors.Is(err, service.ErrAIUnavailable):
		writeError(w, http.StatusServiceUnavailable, aiUnavailableMessage)
	case err != nil:
		internalError(w, r, err)
	default:
		writeJSON(w, http.StatusOK, draft)
	}
}

// suggestReply は会話の流れから、次に送る返信の案を返す。
func (h *Handler) suggestReply(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	suggestion, err := h.ai.SuggestReply(r.Context(), currentUser(r), id)
	switch {
	case errors.Is(err, model.ErrNotFound):
		writeError(w, http.StatusNotFound, "会話が見つかりません")
	case errors.Is(err, service.ErrAIUnavailable):
		writeError(w, http.StatusServiceUnavailable, aiUnavailableMessage)
	case err != nil:
		internalError(w, r, err)
	default:
		writeJSON(w, http.StatusOK, suggestion)
	}
}
