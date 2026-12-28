package content

import (
	"context"
	"net/http"
	"net/url"
	"time"

	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/clients"
	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/clients/utils"
)

type Client struct {
	*clients.Client
}

type Dependencies = clients.Dependencies

type Error = clients.Error

const (
	procedureGetPost           = "content_get_post"
	procedureSetSummary        = "content_set_summary"
	procedureMarkSummaryFailed = "content_mark_summary_failed"
)

func New(deps Dependencies) *Client {
	return &Client{clients.New("content", deps)}
}

func (c *Client) GetPost(ctx context.Context, id string) (Post, error) {
	raw, err := c.Do(ctx, clients.Request{
		Method:    http.MethodGet,
		Procedure: procedureGetPost,
		Path:      "/api/v1/posts/" + url.PathEscape(id),
	})
	if err != nil {
		return Post{}, err
	}
	var post Post
	if err := utils.DecodeResponse(raw, "content", "get post", &post); err != nil {
		return Post{}, err
	}
	if post.Tags == nil {
		post.Tags = []string{}
	}
	return post, nil
}

func (c *Client) SetSummary(ctx context.Context, id, summary string, baseUpdatedAt time.Time) (bool, error) {
	raw, err := c.Do(ctx, clients.Request{
		Method:    http.MethodPut,
		Procedure: procedureSetSummary,
		Path:      "/api/v1/posts/" + url.PathEscape(id) + "/summary",
		Body:      setSummaryRequest{Summary: summary, BaseUpdatedAt: baseUpdatedAt},
	})
	if err != nil {
		return false, err
	}
	return decodeApplied(raw)
}

func (c *Client) MarkSummaryFailed(ctx context.Context, id string, baseUpdatedAt time.Time) (bool, error) {
	raw, err := c.Do(ctx, clients.Request{
		Method:    http.MethodPost,
		Procedure: procedureMarkSummaryFailed,
		Path:      "/api/v1/posts/" + url.PathEscape(id) + "/summary/mark-failed",
		Body:      markSummaryFailedRequest{BaseUpdatedAt: baseUpdatedAt},
	})
	if err != nil {
		return false, err
	}
	return decodeApplied(raw)
}

func decodeApplied(raw []byte) (bool, error) {
	var resp summaryResponse
	if err := utils.DecodeResponse(raw, "content", "summary", &resp); err != nil {
		return false, err
	}
	return resp.Applied, nil
}
