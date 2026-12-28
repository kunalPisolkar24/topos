package contracts

import "time"

type Result struct {
	Deleted   int
	Claimed   int
	Published int
	Failed    int
}

type Parameters struct {
	SessionCleanupBatchLimit        int
	OutboxBatchLimit                int
	OutboxClaimLease                time.Duration
	PostIndexCleanupBatchLimit      int
	PostIndexCleanupRetentionDays   int
	InteractionCleanupBatchLimit    int
	InteractionCleanupRetentionDays int
}

type Header struct {
	Key   string
	Value []byte
}

type Message struct {
	Topic   string
	Key     []byte
	Value   []byte
	Headers []Header
}
