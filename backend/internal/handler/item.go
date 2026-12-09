package handler

import (
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/keigo/uttc-hackathon/backend/internal/model"
	"github.com/keigo/uttc-hackathon/backend/internal/service"
)

// 出品リクエスト全体の上限。画像の上限に、その他の項目の分を足している。
const maxCreateItemBytes = service.MaxImageBytes + 1<<20

func (h *Handler) listItems(w http.ResponseWriter, r *http.Request) {
	items, err := h.items.List(r.Context(), r.URL.Query().Get("q"))
	var invalid *service.ValidationError
	switch {
	case errors.As(err, &invalid):
		writeError(w, http.StatusBadRequest, invalid.Message)
	case err != nil:
		internalError(w, r, err)
	default:
		writeJSON(w, http.StatusOK, map[string]any{"items": items})
	}
}

func (h *Handler) getItem(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	item, err := h.items.Get(r.Context(), id)
	switch {
	case errors.Is(err, model.ErrNotFound):
		writeError(w, http.StatusNotFound, "商品が見つかりません")
	case err != nil:
		internalError(w, r, err)
	default:
		writeJSON(w, http.StatusOK, item)
	}
}

func (h *Handler) getItemImage(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	image, err := h.items.Image(r.Context(), id)
	switch {
	case errors.Is(err, model.ErrNotFound):
		writeError(w, http.StatusNotFound, "画像が見つかりません")
	case err != nil:
		internalError(w, r, err)
	default:
		w.Header().Set("Content-Type", image.ContentType)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		// 商品の画像は出品後に変わらないので、長くキャッシュさせる
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		w.Write(image.Data) //nolint:errcheck // 切断されたクライアントには何もできない
	}
}

// createItem は multipart/form-data で title, description, price と、任意の image を受け取る。
func (h *Handler) createItem(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxCreateItemBytes)
	if err := r.ParseMultipartForm(maxCreateItemBytes); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeError(w, http.StatusRequestEntityTooLarge, "画像は5MB以内にしてください")
			return
		}
		writeError(w, http.StatusBadRequest, "リクエストの形式が正しくありません")
		return
	}
	defer r.MultipartForm.RemoveAll() //nolint:errcheck // 一時ファイルの掃除

	price, err := strconv.Atoi(r.FormValue("price"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "価格は数字で入力してください")
		return
	}

	var image []byte
	file, _, err := r.FormFile("image")
	switch {
	case errors.Is(err, http.ErrMissingFile):
		// 画像なしの出品
	case err != nil:
		writeError(w, http.StatusBadRequest, "画像を読み込めませんでした")
		return
	default:
		defer file.Close()
		if image, err = io.ReadAll(file); err != nil {
			internalError(w, r, err)
			return
		}
	}

	item, err := h.items.Create(r.Context(), currentUser(r), service.CreateItemInput{
		Title:       r.FormValue("title"),
		Description: r.FormValue("description"),
		Price:       price,
		Image:       image,
	})
	var invalid *service.ValidationError
	switch {
	case errors.As(err, &invalid):
		writeError(w, http.StatusBadRequest, invalid.Message)
	case err != nil:
		internalError(w, r, err)
	default:
		writeJSON(w, http.StatusCreated, item)
	}
}

func (h *Handler) purchaseItem(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	item, err := h.items.Purchase(r.Context(), currentUser(r), id)
	switch {
	case errors.Is(err, model.ErrNotFound):
		writeError(w, http.StatusNotFound, "商品が見つかりません")
	case errors.Is(err, model.ErrOwnItem):
		writeError(w, http.StatusForbidden, "自分が出品した商品は購入できません")
	case errors.Is(err, model.ErrSoldOut):
		writeError(w, http.StatusConflict, "この商品は売り切れました")
	case err != nil:
		internalError(w, r, err)
	default:
		writeJSON(w, http.StatusOK, item)
	}
}

func (h *Handler) listMyItems(w http.ResponseWriter, r *http.Request) {
	items, err := h.items.ListBySeller(r.Context(), currentUser(r).ID)
	if err != nil {
		internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) listMyPurchases(w http.ResponseWriter, r *http.Request) {
	purchases, err := h.items.ListPurchases(r.Context(), currentUser(r).ID)
	if err != nil {
		internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"purchases": purchases})
}

// pathID はパスの {id} を読む。数値でなければ 404 を書いて false を返す。
func pathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusNotFound, "ページが見つかりません")
		return 0, false
	}
	return id, true
}
