// Package jobs defines the scheduled calls the runner executes.
package jobs

import (
	"sort"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/jobs/payments"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/jobs/sessions"
)

// Registry is the fixed set of jobs both entrypoints draw from.
type Registry struct {
	jobs map[string]Job
}

// NewRegistry registers every job once.
func NewRegistry() *Registry {
	registry := &Registry{jobs: make(map[string]Job)}
	for _, job := range []Job{
		sessions.SessionCleanup{},
		payments.PaymentSweep{},
		payments.PaymentEventsCleanup{},
		payments.PaymentBatch{},
	} {
		registry.jobs[job.Name()] = job
	}
	return registry
}

// Lookup returns the job registered under name.
func (r *Registry) Lookup(name string) (Job, bool) {
	job, ok := r.jobs[name]
	return job, ok
}

// Names returns the registered names in stable order.
func (r *Registry) Names() []string {
	names := make([]string, 0, len(r.jobs))
	for name := range r.jobs {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
