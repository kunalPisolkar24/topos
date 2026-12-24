package interactions

import (
	interactionsrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/interactions"
)

type InteractionDependencies struct {
	Interactions interactionsrepo.InteractionRepository
}

type interactionService struct {
	interactions interactionsrepo.InteractionRepository
}

func NewInteractionService(deps InteractionDependencies) InteractionService {
	return &interactionService{interactions: deps.Interactions}
}

var _ InteractionService = (*interactionService)(nil)
