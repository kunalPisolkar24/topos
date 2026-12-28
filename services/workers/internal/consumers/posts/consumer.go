package posts

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/workers/internal/consumers/contracts"
	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/clients"
	aiclient "github.com/kunalPisolkar24/topos/services/workers/internal/platform/clients/ai"
	contentclient "github.com/kunalPisolkar24/topos/services/workers/internal/platform/clients/content"
)

type Consumer struct {
	content ContentClient
	ai      AIClient
	logger  *zap.Logger
}

func New(deps Dependencies) *Consumer {
	logger := deps.Logger
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Consumer{content: deps.Content, ai: deps.AI, logger: logger}
}

func (c *Consumer) Name() string { return consumerName }

func (c *Consumer) Handle(ctx context.Context, msg contracts.Message) error {
	eventType := strings.TrimSpace(msg.Headers[headerEventType])
	postID := postIDOf(msg)
	if postID == "" {
		return contracts.Permanent(fmt.Errorf("posts: message has no post id"))
	}
	key := idempotencyKeyOf(msg)

	if isDeleted(msg, eventType) {
		return c.deletePost(ctx, postID, key)
	}
	if eventType != "" && eventType != eventPostCreated && eventType != eventPostUpdated {
		return contracts.Permanent(fmt.Errorf("posts: unknown event_type %q", eventType))
	}

	post, skip, err := c.fetchPost(ctx, postID)
	if err != nil {
		return err
	}
	if skip {
		return nil
	}

	summary, err := c.ensureSummary(ctx, post)
	if err != nil {
		return err
	}
	if summary == nil {
		return nil
	}

	if err := c.index(ctx, post, *summary, key); err != nil {
		return err
	}
	c.logger.Info("posts: post indexed",
		zap.String("post_id", postID),
		zap.String("event_type", eventType),
		zap.String("outbox_id", msg.Headers[headerOutboxID]))
	return nil
}

func (c *Consumer) deletePost(ctx context.Context, postID, key string) error {
	if err := c.ai.DeletePost(ctx, postID, key); err != nil {
		if isPermanentStatus(err) {
			return contracts.Permanent(err)
		}
		return err
	}
	c.logger.Info("posts: post removed from index", zap.String("post_id", postID))
	return nil
}

func (c *Consumer) ensureSummary(ctx context.Context, post contentclient.Post) (*string, error) {
	switch post.SummaryStatus {
	case summaryCompleted:
		summary := post.Summary
		return &summary, nil
	case summaryFailed:
		summary := ""
		return &summary, nil
	case summaryPending:
		return c.generateSummary(ctx, post)
	default:
		return nil, contracts.Permanent(fmt.Errorf("posts: unknown summary_status %q", post.SummaryStatus))
	}
}

func (c *Consumer) generateSummary(ctx context.Context, post contentclient.Post) (*string, error) {
	generated, err := c.ai.CreateSummary(ctx, truncateRunes(post.Body, maxSummaryChars))
	if err != nil {
		if isPermanentStatus(err) {
			c.markFailed(ctx, post)
			return nil, contracts.Permanent(err)
		}
		return nil, err
	}
	generated = strings.TrimSpace(generated)
	if generated == "" {
		c.markFailed(ctx, post)
		return nil, contracts.Permanent(fmt.Errorf("posts: ai returned an empty summary for post %s", post.ID))
	}

	applied, err := c.content.SetSummary(ctx, post.ID, generated, post.UpdatedAt)
	if err != nil {
		switch statusCodeOf(err) {
		case http.StatusPreconditionFailed, http.StatusNotFound:
			c.logger.Info("posts: summary write superseded or post gone, skipping",
				zap.String("post_id", post.ID), zap.Int("status", statusCodeOf(err)))
			return nil, nil
		}
		if isPermanentStatus(err) {
			return nil, contracts.Permanent(err)
		}
		return nil, err
	}
	if applied {
		return &generated, nil
	}

	fresh, skip, err := c.fetchPost(ctx, post.ID)
	if err != nil {
		return nil, err
	}
	if skip {
		return nil, nil
	}
	if fresh.SummaryStatus == summaryPending {
		return nil, fmt.Errorf("posts: summary not applied and post %s still pending", post.ID)
	}
	summary, err := c.ensureSummary(ctx, fresh)
	if err != nil {
		return nil, err
	}
	if summary == nil {
		return nil, nil
	}
	indexSummary := *summary
	return &indexSummary, nil
}

func (c *Consumer) index(ctx context.Context, post contentclient.Post, summary, key string) error {
	if err := c.ai.IndexPost(ctx, aiclient.IndexInput{
		PostID:    post.ID,
		Title:     post.Title,
		Body:      post.Body,
		Summary:   summary,
		Tags:      post.Tags,
		CreatedAt: post.CreatedAt,
	}, key); err != nil {
		if isPermanentStatus(err) {
			return contracts.Permanent(err)
		}
		return err
	}
	return nil
}

func (c *Consumer) fetchPost(ctx context.Context, postID string) (contentclient.Post, bool, error) {
	post, err := c.content.GetPost(ctx, postID)
	if err != nil {
		if statusCodeOf(err) == http.StatusNotFound {
			c.logger.Info("posts: post not found, skipping", zap.String("post_id", postID))
			return contentclient.Post{}, true, nil
		}
		if isPermanentStatus(err) {
			return contentclient.Post{}, false, contracts.Permanent(err)
		}
		return contentclient.Post{}, false, err
	}
	return post, false, nil
}

func (c *Consumer) markFailed(ctx context.Context, post contentclient.Post) {
	if _, err := c.content.MarkSummaryFailed(ctx, post.ID, post.UpdatedAt); err != nil {
		c.logger.Warn("posts: mark summary failed failed",
			zap.String("post_id", post.ID), zap.Error(err))
	}
}

func postIDOf(msg contracts.Message) string {
	if id := strings.TrimSpace(msg.Headers[headerAggregateID]); id != "" {
		return id
	}
	if id := strings.TrimSpace(string(msg.Key)); id != "" {
		return id
	}
	return strings.TrimSpace(string(msg.Value))
}

func idempotencyKeyOf(msg contracts.Message) string {
	if id := strings.TrimSpace(msg.Headers[headerOutboxID]); id != "" {
		return id
	}
	return fmt.Sprintf("%s-%d-%d", msg.Topic, msg.Partition, msg.Offset)
}

func isDeleted(msg contracts.Message, eventType string) bool {
	if eventType == eventPostDeleted {
		return true
	}
	return eventType == "" && len(msg.Value) == 0
}

func statusCodeOf(err error) int {
	var clientErr *clients.Error
	if errors.As(err, &clientErr) {
		return clientErr.StatusCode
	}
	return 0
}

func isPermanentStatus(err error) bool {
	switch statusCodeOf(err) {
	case http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden, http.StatusUnprocessableEntity:
		return true
	default:
		return false
	}
}

func truncateRunes(s string, max int) string {
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return string(runes[:max])
}
