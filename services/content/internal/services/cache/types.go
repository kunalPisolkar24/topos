package cache

import (
	chatmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/chats"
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
