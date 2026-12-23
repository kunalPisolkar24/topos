package cache

import authmodels "github.com/kunalPisolkar24/detectAI/services/users/internal/models/auth"

type envelope struct {
	Version int             `json:"v"`
	User    authmodels.User `json:"user"`
}

type sessionEnvelope struct {
	Version int                      `json:"v"`
	Epoch   string                   `json:"e"`
	Lookup  authmodels.SessionLookup `json:"l"`
}
