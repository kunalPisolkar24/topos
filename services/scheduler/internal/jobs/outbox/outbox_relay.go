package outbox

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/jobs/contracts"
)

type OutboxRelay struct{}

func (OutboxRelay) Name() string { return contracts.OutboxRelayName }

func (OutboxRelay) Run(ctx context.Context, clients contracts.Clients, params contracts.Parameters) (contracts.Result, error) {
	request := claimRequest{
		ClaimedBy:    claimedBy,
		LeaseSeconds: int(params.OutboxClaimLease.Seconds()),
		Limit:        params.OutboxBatchLimit,
	}

	raw, err := clients.Content.Post(ctx, outboxClaimPath, request)
	if err != nil {
		return contracts.Result{}, err
	}
	var response claimResponse
	if err := json.Unmarshal(raw, &response); err != nil {
		return contracts.Result{}, fmt.Errorf("content: decode %s response: %w", outboxClaimPath, err)
	}
	return contracts.Result{Claimed: len(response.Events)}, nil
}
