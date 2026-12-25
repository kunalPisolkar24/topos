package payments

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/jobs/contracts"
)

// PaymentSweep cancels subscriptions whose current period has ended.
type PaymentSweep struct{}

func (PaymentSweep) Name() string { return contracts.PaymentSweepName }

func (PaymentSweep) Run(ctx context.Context, client contracts.Poster, params contracts.Parameters) (contracts.Result, error) {
	request := sweepRequest{
		Environment: params.SweepEnvironment,
		BatchLimit:  params.PaymentSweepBatchLimit,
		SweepTime:   time.Now().UTC().Format(time.RFC3339Nano),
	}

	raw, err := client.Post(ctx, paymentSweepPath, request)
	if err != nil {
		return contracts.Result{}, err
	}
	var response sweepResponse
	if err := json.Unmarshal(raw, &response); err != nil {
		return contracts.Result{}, fmt.Errorf("users: decode %s response: %w", paymentSweepPath, err)
	}
	return contracts.Result{Canceled: response.Canceled}, nil
}
