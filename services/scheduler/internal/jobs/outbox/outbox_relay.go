package outbox

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/jobs/contracts"
)

type OutboxRelay struct{}

func (OutboxRelay) Name() string { return contracts.OutboxRelayName }

func (OutboxRelay) Run(ctx context.Context, clients contracts.Clients, params contracts.Parameters) (contracts.Result, error) {
	claimedBy := runClaimedBy()
	request := claimRequest{
		ClaimedBy:    claimedBy,
		LeaseSeconds: int(params.OutboxClaimLease.Seconds()),
		Limit:        params.OutboxBatchLimit,
	}

	var result contracts.Result
	for {
		raw, err := clients.Content.Post(ctx, outboxClaimPath, request)
		if err != nil {
			return result, err
		}
		var response claimResponse
		if err := json.Unmarshal(raw, &response); err != nil {
			return result, fmt.Errorf("content: decode %s response: %w", outboxClaimPath, err)
		}
		if len(response.Events) == 0 {
			return result, nil
		}
		result.Claimed += len(response.Events)
		if clients.Publisher == nil {
			return result, fmt.Errorf("outbox: kafka publisher not configured")
		}

		published, failed, err := publishBatch(ctx, clients, response.Events, claimedBy)
		result.Published += published
		result.Failed += failed
		if err != nil {
			return result, err
		}
		if params.OutboxBatchLimit <= 0 || len(response.Events) < params.OutboxBatchLimit {
			return result, nil
		}
		if ctx.Err() != nil {
			return result, nil
		}
	}
}

func publishBatch(ctx context.Context, clients contracts.Clients, events []claimedEvent, claimedBy string) (int, int, error) {
	published := 0
	for _, event := range events {
		msg, cause := toMessage(event)
		if cause == nil {
			cause = clients.Publisher.Publish(ctx, msg)
		}
		if cause != nil {
			if markErr := markFailed(ctx, clients.Content, event.ID, claimedBy, cause); markErr != nil {
				return published, 0, errors.Join(
					fmt.Errorf("outbox: publish event %s: %w", event.ID, cause),
					fmt.Errorf("outbox: mark event %s failed: %w", event.ID, markErr),
				)
			}
			return published, 1, fmt.Errorf("outbox: publish event %s: %w", event.ID, cause)
		}
		if err := markPublished(ctx, clients.Content, event.ID, claimedBy); err != nil {
			return published, 0, fmt.Errorf("outbox: mark event %s published: %w", event.ID, err)
		}
		published++
	}
	return published, 0, nil
}

func runClaimedBy() string {
	var identity [8]byte
	if _, err := rand.Read(identity[:]); err == nil {
		return claimedByPrefix + "-" + hex.EncodeToString(identity[:])
	}
	return fmt.Sprintf("%s-%d", claimedByPrefix, time.Now().UnixNano())
}

func toMessage(event claimedEvent) (contracts.Message, error) {
	if event.Topic != topicPosts && event.Topic != topicUserInteracted {
		return contracts.Message{}, fmt.Errorf("unsupported topic %q", event.Topic)
	}
	if strings.TrimSpace(event.Key) == "" {
		return contracts.Message{}, fmt.Errorf("event %s has empty key", event.ID)
	}

	var value []byte
	if event.Type == eventTypePostDeleted {
		value = nil
	} else {
		if strings.TrimSpace(event.Payload) == "" {
			return contracts.Message{}, fmt.Errorf("event %s has empty payload for type %s", event.ID, event.Type)
		}
		value = []byte(event.Payload)
	}

	return contracts.Message{
		Topic: event.Topic,
		Key:   []byte(event.Key),
		Value: value,
		Headers: []contracts.Header{
			{Key: "outbox_id", Value: []byte(event.ID)},
			{Key: "event_type", Value: []byte(event.Type)},
			{Key: "aggregate_id", Value: []byte(event.AggregateID)},
			{Key: "seq", Value: []byte(strconv.FormatInt(event.Seq, 10))},
		},
	}, nil
}

func markPublished(ctx context.Context, content contracts.Poster, id string, claimedBy string) error {
	path := fmt.Sprintf(markPublishedPath, url.PathEscape(id))
	_, err := content.Post(ctx, path, markPublishedRequest{ClaimedBy: claimedBy})
	return err
}

func markFailed(ctx context.Context, content contracts.Poster, id string, claimedBy string, cause error) error {
	path := fmt.Sprintf(markFailedPath, url.PathEscape(id))
	_, err := content.Post(ctx, path, markFailedRequest{ClaimedBy: claimedBy, Error: lastError(cause)})
	return err
}

func lastError(cause error) string {
	text := cause.Error()
	if runes := []rune(text); len(runes) > maxLastErrorChars {
		return string(runes[:maxLastErrorChars])
	}
	return text
}
