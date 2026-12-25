// Package consumers registers the queue consumers both entrypoints draw from.
package consumers

import "github.com/kunalPisolkar24/topos/services/workers/internal/consumers/contracts"

// Registry routes a queue ARN (Lambda) to its consumer.
type Registry struct {
	byARN map[string]contracts.Consumer
}

func NewRegistry(byARN map[string]contracts.Consumer) *Registry {
	routes := make(map[string]contracts.Consumer, len(byARN))
	for arn, consumer := range byARN {
		if arn != "" && consumer != nil {
			routes[arn] = consumer
		}
	}
	return &Registry{byARN: routes}
}

// Lookup returns the consumer registered for a queue ARN.
func (r *Registry) Lookup(queueARN string) (contracts.Consumer, bool) {
	consumer, ok := r.byARN[queueARN]
	return consumer, ok
}
