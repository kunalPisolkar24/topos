package payments

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/jobs/contracts"
)

// PaymentEventsCleanup deletes processed payment events older than the retention window.
type PaymentEventsCleanup struct{}

func (PaymentEventsCleanup) Name() string { return contracts.PaymentEventsCleanupName }

func (PaymentEventsCleanup) Run(ctx context.Context, client contracts.Poster, params contracts.Parameters) (contracts.Result, error) {
	request := cleanupRequest{
		OlderThan:  protoDuration(params.PaymentEventsOlderThan),
		BatchLimit: params.PaymentEventsCleanupLimit,
	}

	raw, err := client.Post(ctx, paymentEventsCleanupPath, request)
	if err != nil {
		return contracts.Result{}, err
	}
	var response cleanupResponse
	if err := json.Unmarshal(raw, &response); err != nil {
		return contracts.Result{}, fmt.Errorf("users: decode %s response: %w", paymentEventsCleanupPath, err)
	}
	return contracts.Result{Deleted: response.Deleted}, nil
}
