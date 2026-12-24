package graph

import (
	chatsvc "github.com/kunalPisolkar24/topos/services/content/internal/services/chats"
	interactionsvc "github.com/kunalPisolkar24/topos/services/content/internal/services/interactions"
	postsvc "github.com/kunalPisolkar24/topos/services/content/internal/services/posts"
	tagsvc "github.com/kunalPisolkar24/topos/services/content/internal/services/tags"
)

// Resolver is the dependency bundle behind every GraphQL resolver. The
// services are the transport-neutral use-case layer; nothing here knows
// about HTTP or protobuf.
type Resolver struct {
	ChatService        chatsvc.ChatService
	PostService        postsvc.PostService
	TagService         tagsvc.TagService
	InteractionService interactionsvc.InteractionService
}

func NewResolver(chats chatsvc.ChatService, posts postsvc.PostService, tags tagsvc.TagService, interactions interactionsvc.InteractionService) *Resolver {
	return &Resolver{ChatService: chats, PostService: posts, TagService: tags, InteractionService: interactions}
}
