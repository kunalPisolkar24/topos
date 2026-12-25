package queue

// Message is one received delivery; no SDK type crosses this seam.
type Message struct {
	ID            string
	ReceiptHandle string
	Body          []byte
	Attributes    map[string]string
}
