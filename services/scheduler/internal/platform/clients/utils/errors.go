package utils

import (
	"encoding/json"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/observability"
)

type errorPayload struct {
	Code string `json:"code"`
}

func ErrorCodeOf(raw []byte) observability.DownstreamCode {
	var payload errorPayload
	if err := json.Unmarshal(raw, &payload); err == nil && payload.Code != "" {
		return observability.DownstreamCode(payload.Code)
	}
	return observability.DownstreamError
}
