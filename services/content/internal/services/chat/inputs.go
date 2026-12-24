package chat

import (
	chatrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/chat"
)

type Dependencies struct {
	Repo chatrepo.Repository
}
