package postindex

import (
	"context"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/jobs/contracts"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/jobs/utils"
)

type PostIndexCleanup struct{}

func (PostIndexCleanup) Name() string { return contracts.PostIndexCleanupName }

func (PostIndexCleanup) Run(ctx context.Context, clients contracts.Clients, params contracts.Parameters) (contracts.Result, error) {
	request := cleanupRequest{
		BatchLimit:    params.PostIndexCleanupBatchLimit,
		RetentionDays: params.PostIndexCleanupRetentionDays,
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
