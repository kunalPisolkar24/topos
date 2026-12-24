package events

import "time"

// ClaimInput asks for a batch of claimable events under one lease.
// ClaimedBy is the caller's claim token (typically a relay instance id
// plus a per-claim nonce); later mark calls must present it to prove
// they still own the claim.
type ClaimInput struct {
	ClaimedBy string
	Lease     time.Duration
	Limit     int
}

func normalizeClaimLimit(limit int) int {
	if limit <= 0 {
		return DefaultClaimLimit
	}
	if limit > MaxClaimLimit {
		return MaxClaimLimit
	}
	return limit
}
