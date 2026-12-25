package queue

import "github.com/kunalPisolkar24/topos/services/workers/internal/consumers/contracts"

func contractsOf(msgs []Message) []contracts.Message {
	out := make([]contracts.Message, 0, len(msgs))
	for _, msg := range msgs {
		out = append(out, contracts.Message{
			ID: msg.ID, Body: msg.Body, Attributes: msg.Attributes,
		})
	}
	return out
}
