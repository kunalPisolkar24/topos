package interactions

import (
	"time"

	"github.com/kunalPisolkar24/topos/services/content/internal/platform/db"
	eventsrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/events"
	interactionsrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/interactions"
)

// InteractionDependencies is the service's collaborator set. Events
// and Tx compose each newly recorded interaction with its
// user.interacted append in one transaction, so they are required
// alongside Interactions.
type InteractionDependencies struct {
	Interactions interactionsrepo.InteractionRepository
	Events       eventsrepo.EventRepository
	Tx           db.Transactor
	Clock        func() time.Time
}

type interactionService struct {
	interactions interactionsrepo.InteractionRepository
	events       eventsrepo.EventRepository
	tx           db.Transactor
	clock        func() time.Time
}

func NewInteractionService(deps InteractionDependencies) InteractionService {
	clock := deps.Clock
	if clock == nil {
		clock = time.Now
	}
	return &interactionService{interactions: deps.Interactions, events: deps.Events, tx: deps.Tx, clock: clock}
}

var _ InteractionService = (*interactionService)(nil)
