package jobs

import (
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/jobs/interactionevents"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/jobs/outbox"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/jobs/postindex"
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
		postindex.PostIndexCleanup{},
		interactionevents.InteractionCleanup{},
	} {
		registry.jobs[job.Name()] = job
	}
	return registry
}

func (r *Registry) Lookup(name string) (Job, bool) {
	job, ok := r.jobs[name]
	return job, ok
}
