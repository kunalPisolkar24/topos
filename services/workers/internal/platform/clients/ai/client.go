package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/clients"
)

type Client struct {
	*clients.Client
}

type Dependencies = clients.Dependencies

type Error = clients.Error

const (
	procedureCreateSummary = "ai_create_summary"
	procedureIndexPost     = "ai_index_post"
	procedureDeletePost    = "ai_delete_post"
)

func New(deps Dependencies) *Client {
	return &Client{clients.New("ai", deps)}
}

func (c *Client) CreateSummary(ctx context.Context, text string) (string, error) {
	raw, err := c.Do(ctx, clients.Request{
		Method:    http.MethodPost,
		Procedure: procedureCreateSummary,
		Path:      "/api/v1/ai/summary",
		Body:      summaryRequest{Text: text},
	})
	if err != nil {
		return "", err
	}
	var resp summaryResponse
	if err := json.Unmarshal(raw, &resp); err != nil {
		return "", fmt.Errorf("ai: decode summary response: %w", err)
	}
	return resp.Summary, nil
}

func (c *Client) IndexPost(ctx context.Context, in IndexInput, idempotencyKey string) error {
	tags := in.Tags
	if tags == nil {
		tags = []string{}
	}
	_, err := c.Do(ctx, clients.Request{
		Method:    http.MethodPut,
		Procedure: procedureIndexPost,
		Path:      "/api/v1/ai/posts/" + url.PathEscape(in.PostID),
		Body: indexRequest{
			Title:     in.Title,
			Body:      in.Body,
			Summary:   in.Summary,
			Tags:      tags,
			CreatedAt: in.CreatedAt,
		},
		Headers: map[string]string{"Idempotency-Key": idempotencyKey},
	})
	return err
}

func (c *Client) DeletePost(ctx context.Context, postID, idempotencyKey string) error {
	_, err := c.Do(ctx, clients.Request{
		Method:    http.MethodDelete,
		Procedure: procedureDeletePost,
		Path:      "/api/v1/ai/posts/" + url.PathEscape(postID),
		Headers:   map[string]string{"Idempotency-Key": idempotencyKey},
	})
	return err
}
