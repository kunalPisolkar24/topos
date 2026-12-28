package userinteractions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/workers/internal/consumers/contracts"
	"github.com/kunalPisolkar24/topos/services/workers/internal/platform/clients"
	aiclient "github.com/kunalPisolkar24/topos/services/workers/internal/platform/clients/ai"
)

type Consumer struct {
	ai     AIClient
	logger *zap.Logger
}

type payload struct {
	UserID string `json:"userId"`
	PostID string `json:"postId"`
	Kind   string `json:"kind"`
}

func New(deps Dependencies) *Consumer {
	logger := deps.Logger
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Consumer{ai: deps.AI, logger: logger}
}

func (c *Consumer) Name() string { return consumerName }

func (c *Consumer) Handle(ctx context.Context, msg contracts.Message) error {
	eventType := strings.TrimSpace(msg.Headers[headerEventType])
	if eventType != "" && eventType != eventUserInteracted {
		return contracts.Permanent(fmt.Errorf("user-interactions: unknown event_type %q", eventType))
	}

	var in payload
	if err := json.Unmarshal(msg.Value, &in); err != nil {
		return contracts.Permanent(fmt.Errorf("user-interactions: decode payload: %w", err))
	}
	in.UserID = strings.TrimSpace(in.UserID)
	in.PostID = strings.TrimSpace(in.PostID)
	in.Kind = strings.TrimSpace(in.Kind)
	if in.UserID == "" {
		return contracts.Permanent(fmt.Errorf("user-interactions: payload has no userId"))
	}
	if in.PostID == "" {
		return contracts.Permanent(fmt.Errorf("user-interactions: payload has no postId"))
	}
	if !validKind(in.Kind) {
		return contracts.Permanent(fmt.Errorf("user-interactions: unknown kind %q", in.Kind))
	}

	key := idempotencyKeyOf(msg)
	if err := c.ai.RecordInteraction(ctx, aiclient.InteractionInput{
		UserID: in.UserID,
		PostID: in.PostID,
		Kind:   in.Kind,
	}, key); err != nil {
		if isPermanentStatus(err) {
			return contracts.Permanent(err)
		}
		return err
	}
	c.logger.Info("user-interactions: interaction recorded",
		zap.String("user_id", in.UserID),
		zap.String("post_id", in.PostID),
		zap.String("kind", in.Kind),
		zap.String("outbox_id", msg.Headers[headerOutboxID]))
	return nil
}

func validKind(kind string) bool {
	switch kind {
	case kindView, kindLike, kindSave:
		return true
	default:
		return false
	}
}

func idempotencyKeyOf(msg contracts.Message) string {
	if id := strings.TrimSpace(msg.Headers[headerOutboxID]); id != "" {
		return id
	}
	return fmt.Sprintf("%s-%d-%d", msg.Topic, msg.Partition, msg.Offset)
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
