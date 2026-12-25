package contracts

// Message is one normalized queue delivery; transport types never cross into consumers.
type Message struct {
	ID         string
	SourceARN  string
	Body       []byte
	Attributes map[string]string
}
