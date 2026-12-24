package graph

import (
	chatsvc "github.com/kunalPisolkar24/topos/services/content/internal/services/chats"
)

// Resolver is the dependency bundle behind every GraphQL resolver. The
// service is the transport-neutral use-case layer; nothing here knows
// about HTTP or protobuf.
type Resolver struct {
	ChatService chatsvc.ChatService
}

func NewResolver(chats chatsvc.ChatService) *Resolver {
	return &Resolver{ChatService: chats}
}
