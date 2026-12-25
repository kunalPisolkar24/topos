package sessions

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/jobs/contracts"
)

// SessionCleanup deletes expired and long-revoked sessions in users.
type SessionCleanup struct{}

func (SessionCleanup) Name() string { return contracts.SessionCleanupName }

func (SessionCleanup) Run(ctx context.Context, client contracts.Poster, params contracts.Parameters) (contracts.Result, error) {
	request := cleanupRequest{BatchLimit: params.SessionCleanupBatchLimit}

	raw, err := client.Post(ctx, sessionCleanupPath, request)
	if err != nil {
		return contracts.Result{}, err
	}
	var response cleanupResponse
	if err := json.Unmarshal(raw, &response); err != nil {
		return contracts.Result{}, fmt.Errorf("users: decode %s response: %w", sessionCleanupPath, err)
	}
	return contracts.Result{Deleted: response.Deleted}, nil
}
