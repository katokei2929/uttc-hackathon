// Package gemini は Vertex AI (Gemini Enterprise Agent Platform) 経由で Gemini を呼び出す。
package gemini

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"google.golang.org/genai"

	"github.com/keigo/uttc-hackathon/backend/internal/service"
)

type Client struct {
	client *genai.Client
	model  string
}

// New は Vertex AI のクライアントを作る。
// 認証は Application Default Credentials を使う(Cloud Run ではサービスアカウント)。
func New(ctx context.Context, project, location, model string) (*Client, error) {
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		Backend:  genai.BackendVertexAI,
		Project:  project,
		Location: location,
	})
	if err != nil {
		return nil, err
	}
	return &Client{client: client, model: model}, nil
}

// GenerateJSON は req.Schema に沿った JSON を生成させ、out に読み込む。
func (c *Client) GenerateJSON(ctx context.Context, req service.GenerateRequest, out any) error {
	parts := []*genai.Part{genai.NewPartFromText(req.Prompt)}
	if req.Image != nil {
		parts = append(parts, genai.NewPartFromBytes(req.Image.Data, req.Image.ContentType))
	}

	res, err := c.client.Models.GenerateContent(ctx, c.model,
		[]*genai.Content{genai.NewContentFromParts(parts, genai.RoleUser)},
		&genai.GenerateContentConfig{
			SystemInstruction:  genai.NewContentFromParts([]*genai.Part{genai.NewPartFromText(req.System)}, genai.RoleUser),
			ResponseMIMEType:   "application/json",
			ResponseJsonSchema: req.Schema,
			Temperature:        genai.Ptr[float32](0.4),
		})
	if err != nil {
		return fmt.Errorf("gemini: generate: %w", err)
	}

	text := res.Text()
	if text == "" {
		// 安全フィルタで止められた場合などは本文が空になる
		if res.PromptFeedback != nil && res.PromptFeedback.BlockReason != "" {
			return fmt.Errorf("gemini: prompt blocked: %s", res.PromptFeedback.BlockReason)
		}
		return errors.New("gemini: empty response")
	}
	if err := json.Unmarshal([]byte(text), out); err != nil {
		return fmt.Errorf("gemini: decode response: %w", err)
	}
	return nil
}
