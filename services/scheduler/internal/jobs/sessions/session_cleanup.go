package sessions

import (
	"context"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/jobs/contracts"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/jobs/utils"
)

type SessionCleanup struct{}

func (SessionCleanup) Name() string { return contracts.SessionCleanupName }

func (SessionCleanup) Run(ctx context.Context, clients contracts.Clients, params contracts.Parameters) (contracts.Result, error) {
	request := cleanupRequest{BatchLimit: params.SessionCleanupBatchLimit}

	raw, err := clients.Users.Post(ctx, sessionCleanupPath, request)
	if err != nil {
		return contracts.Result{}, err
	}
	var response cleanupResponse
	if err := utils.DecodeResponse(raw, "users", sessionCleanupPath, &response); err != nil {
		return contracts.Result{}, err
	}
	return contracts.Result{Deleted: response.Deleted}, nil
}
