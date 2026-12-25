package jobs

import (
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/jobs/contracts"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/jobs/payments"
	"github.com/kunalPisolkar24/topos/services/scheduler/internal/jobs/sessions"
)

type (
	Result     = contracts.Result
	Parameters = contracts.Parameters
	Job        = contracts.Job
	Poster     = contracts.Poster

	SessionCleanup       = sessions.SessionCleanup
	PaymentSweep         = payments.PaymentSweep
	PaymentEventsCleanup = payments.PaymentEventsCleanup
	PaymentBatch         = payments.PaymentBatch
)
