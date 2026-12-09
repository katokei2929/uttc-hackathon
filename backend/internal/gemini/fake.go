package gemini

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/keigo/uttc-hackathon/backend/internal/service"
)

// Fake は Gemini を呼ばずに固定の応答を返す。
// 認証情報のないローカル環境で、画面の動きを確かめるために使う(AI_BACKEND=fake)。
//
// 依頼がどの機能のものかは、応答スキーマの項目名で見分ける。
// 出品審査では、商品名か説明に「禁止」を含むものを出品禁止として扱う。
type Fake struct{}

func (Fake) GenerateJSON(_ context.Context, req service.GenerateRequest, out any) error {
	properties, _ := req.Schema["properties"].(map[string]any)

	var response map[string]any
	switch {
	case properties["suggestedPrice"] != nil:
		response = map[string]any{
			"title":          "(仮)AIが整えた商品名",
			"description":    "(仮の応答)これはローカル確認用の説明文です。\n本番では Gemini が商品名・メモ・写真から説明文を作ります。",
			"suggestedPrice": 1200,
			"priceReason":    "(仮の応答)ローカル確認用の固定の価格です。",
		}
	case properties["prohibited"] != nil:
		prohibited := strings.Contains(req.Prompt, "禁止")
		reason := ""
		if prohibited {
			reason = "(仮の応答)出品が禁止されている商品です"
		}
		response = map[string]any{"prohibited": prohibited, "reason": reason}
	default:
		response = map[string]any{"reply": "(仮の応答)お問い合わせありがとうございます。ご検討よろしくお願いいたします。"}
	}

	data, err := json.Marshal(response)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, out)
}
