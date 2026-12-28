package jobs

import (
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/jobs/contracts"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/jobs/interactionevents"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/jobs/outbox"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/jobs/postindex"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/jobs/sessions"
)

type (
	Result     = contracts.Result
	Parameters = contracts.Parameters
	Job        = contracts.Job
	Poster     = contracts.Poster
	Publisher  = contracts.Publisher
	Clients    = contracts.Clients
	Message    = contracts.Message
	Header     = contracts.Header

	SessionCleanup     = sessions.SessionCleanup
	OutboxRelay        = outbox.OutboxRelay
	PostIndexCleanup   = postindex.PostIndexCleanup
	InteractionCleanup = interactionevents.InteractionCleanup
)
