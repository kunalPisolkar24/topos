package interactionevents

import (
	"context"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/jobs/contracts"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/jobs/utils"
)

type InteractionCleanup struct{}

func (InteractionCleanup) Name() string { return contracts.InteractionCleanupName }

func (InteractionCleanup) Run(ctx context.Context, clients contracts.Clients, params contracts.Parameters) (contracts.Result, error) {
	request := cleanupRequest{
		BatchLimit:    params.InteractionCleanupBatchLimit,
		RetentionDays: params.InteractionCleanupRetentionDays,
	}

	raw, err := clients.AI.Post(ctx, cleanupPath, request)
	if err != nil {
		return contracts.Result{}, err
	}
	var response cleanupResponse
	if err := utils.DecodeResponse(raw, "ai", cleanupPath, &response); err != nil {
		return contracts.Result{}, err
	}
	return contracts.Result{Deleted: response.Deleted}, nil
}
