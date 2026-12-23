package ratelimit

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"
)

type refusalBody struct {
	Code         string `json:"code"`
	Message      string `json:"message"`
	RetryAfterMs int64  `json:"retryAfterMs"`
	Limit        int    `json:"limit"`
	Remaining    int    `json:"remaining"`
}

// WriteRefusal answers a *Refusal with HTTP 429 and the budget headers.
func WriteRefusal(w http.ResponseWriter, err error) {
	refusal, ok := err.(*Refusal)
	if !ok {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	decision := refusal.Decision
	retryAfter := decision.RetryAfter
	if retryAfter < time.Second {
		retryAfter = time.Second
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Retry-After", strconv.Itoa(int(retryAfter.Seconds())))
	w.Header().Set("X-RateLimit-Limit", strconv.Itoa(decision.Limit))
	w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(decision.Remaining))
	w.WriteHeader(http.StatusTooManyRequests)
	_ = json.NewEncoder(w).Encode(refusalBody{
		Code:         "RATE_LIMITED",
		Message:      errRateLimitExceeded.Error(),
		RetryAfterMs: decision.RetryAfter.Milliseconds(),
		Limit:        decision.Limit,
		Remaining:    decision.Remaining,
	})
}
