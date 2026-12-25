package payments

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/jobs/contracts"
)

// PaymentBatch asks users to claim and process one batch of payment events.
type PaymentBatch struct{}

func (PaymentBatch) Name() string { return contracts.PaymentBatchName }

func (PaymentBatch) Run(ctx context.Context, client contracts.Poster, params contracts.Parameters) (contracts.Result, error) {
	request := batchRequest{
		BatchLimit: params.PaymentBatchLimit,
		Lease:      protoDuration(params.PaymentBatchLease),
	}

	raw, err := client.Post(ctx, paymentBatchPath, request)
	if err != nil {
		return contracts.Result{}, err
	}
	var response batchResponse
	if err := json.Unmarshal(raw, &response); err != nil {
		return contracts.Result{}, fmt.Errorf("users: decode %s response: %w", paymentBatchPath, err)
	}
	return contracts.Result{
		Applied:  response.Applied,
		Stale:    response.Stale,
		Ignored:  response.Ignored,
		Retried:  response.Retried,
		Orphaned: response.Orphaned,
	}, nil
}
