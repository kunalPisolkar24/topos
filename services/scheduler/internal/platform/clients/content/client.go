package content

import "github.com/kunalPisolkar24/topos/services/scheduler/internal/platform/clients"

type Client struct {
	*clients.Client
}

type Dependencies = clients.Dependencies

type Error = clients.Error

func New(deps Dependencies) *Client {
	return &Client{clients.New("content", deps)}
}
