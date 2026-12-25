package usersclient

// IngestRequest is the users PaymentWorkerService.IngestEvent wire shape;
// OccurredAt is an RFC3339 timestamp and Payload marshals as base64.
type IngestRequest struct {
	EventID        string `json:"eventId"`
	Environment    string `json:"environment"`
	EventType      string `json:"eventType"`
	OccurredAt     string `json:"occurredAt"`
	NotificationID string `json:"notificationId,omitempty"`
	Source         string `json:"source,omitempty"`
	UserID         string `json:"userId,omitempty"`
	CustomerID     string `json:"customerId,omitempty"`
	SubscriptionID string `json:"subscriptionId,omitempty"`
	TransactionID  string `json:"transactionId,omitempty"`
	Payload        []byte `json:"payload"`
}

type ingestResponse struct {
	Inserted bool `json:"inserted"`
}
