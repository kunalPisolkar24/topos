package ai

import (
	"context"
	"net/http"
	"net/url"

	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/clients"
	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/clients/utils"
)

type Client struct {
	*clients.Client
}

type Dependencies = clients.Dependencies

type Error = clients.Error

const (
	procedureCreateSummary     = "ai_create_summary"
	procedureIndexPost         = "ai_index_post"
	procedureDeletePost        = "ai_delete_post"
	procedureRecordInteraction = "ai_record_interaction"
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
	if err := utils.DecodeResponse(raw, "ai", "summary", &resp); err != nil {
		return "", err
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

func (c *Client) RecordInteraction(ctx context.Context, in InteractionInput, idempotencyKey string) error {
	_, err := c.Do(ctx, clients.Request{
		Method:    http.MethodPost,
		Procedure: procedureRecordInteraction,
		Path:      "/api/v1/ai/users/" + url.PathEscape(in.UserID) + "/interactions",
		Body: interactionRequest{
			PostID: in.PostID,
			Kind:   in.Kind,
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
