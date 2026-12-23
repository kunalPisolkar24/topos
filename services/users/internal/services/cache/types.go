package cache

import (
	sessionsmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/sessions"
	usersmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/users"
)

type envelope struct {
	Version int              `json:"v"`
	User    usersmodels.User `json:"user"`
}

type sessionEnvelope struct {
	Version int                          `json:"v"`
	Epoch   string                       `json:"e"`
	Lookup  sessionsmodels.SessionLookup `json:"l"`
}
