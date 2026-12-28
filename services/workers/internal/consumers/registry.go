package consumers

import "github.com/kunalPisolkar24/topos/services/workers/internal/consumers/contracts"

type Registration struct {
	Topic    string
	GroupID  string
	Consumer contracts.Consumer
}

type Registry struct {
	registrations []Registration
}

func NewRegistry(registrations []Registration) *Registry {
	routes := make([]Registration, 0, len(registrations))
	for _, registration := range registrations {
		if registration.Topic == "" || registration.GroupID == "" || registration.Consumer == nil {
			continue
		}
		routes = append(routes, registration)
	}
	return &Registry{registrations: routes}
}

func (r *Registry) Registrations() []Registration {
	out := make([]Registration, len(r.registrations))
	copy(out, r.registrations)
	return out
}

func (r *Registry) Lookup(topic string) (contracts.Consumer, bool) {
	for _, registration := range r.registrations {
		if registration.Topic == topic {
			return registration.Consumer, true
		}
	}
	return nil, false
}
