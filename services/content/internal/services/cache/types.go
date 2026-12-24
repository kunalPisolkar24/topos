package cache

import (
	chatmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/chats"
	postmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/posts"
)

type chatEnvelope struct {
	Version int             `json:"v"`
	Chat    chatmodels.Chat `json:"chat"`
}

type chatListEnvelope struct {
	Version int                     `json:"v"`
	Page    chatmodels.ChatListPage `json:"page"`
}

type chatHeadEnvelope struct {
	Version int             `json:"v"`
	Page    chatmodels.Page `json:"page"`
}

type postEnvelope struct {
	Version int             `json:"v"`
	Post    postmodels.Post `json:"post"`
}

type postPageEnvelope struct {
	Version int                 `json:"v"`
	Page    postmodels.PostPage `json:"page"`
}
