package jobs

import (
	"sort"

	"github.com/kunalPisolkar24/topos/services/scheduler/internal/jobs/outbox"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/jobs/sessions"
)

type Registry struct {
	jobs map[string]Job
}

func NewRegistry() *Registry {
	registry := &Registry{jobs: make(map[string]Job)}
	for _, job := range []Job{
		sessions.SessionCleanup{},
		outbox.OutboxRelay{},
	} {
		registry.jobs[job.Name()] = job
	}
	return registry
}

func (r *Registry) Lookup(name string) (Job, bool) {
	job, ok := r.jobs[name]
	return job, ok
}

func (r *Registry) Names() []string {
	names := make([]string, 0, len(r.jobs))
	for name := range r.jobs {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
