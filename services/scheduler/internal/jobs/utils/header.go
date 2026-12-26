package utils

import "github.com/kunalPisolkar24/topos/services/scheduler/internal/jobs/contracts"

func Header(key string, value string) contracts.Header {
	return contracts.Header{Key: key, Value: []byte(value)}
}
