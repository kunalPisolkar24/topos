package payments

// payloadEnvelope is the fallback id/timestamp source when SQS attributes are absent.
type payloadEnvelope struct {
	EventID    string `json:"event_id"`
	EventType  string `json:"event_type"`
	OccurredAt string `json:"occurred_at"`
}
