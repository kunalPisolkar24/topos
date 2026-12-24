package services

import (
	"time"

	chatmodels "github.com/kunalPisolkar24/detectAI/services/chats/internal/models/chat"
)

type SaveUserMessageInput struct {
	OwnerID   string
	ChatID    string
	MessageID string
	Content   string
	CreatedAt time.Time
}

type SaveAnalysisMessageInput struct {
	OwnerID   string
	ChatID    string
	MessageID string
	CreatedAt time.Time
	Analysis  *chatmodels.Analysis
}

type GetChatHistoryInput struct {
	OwnerID string
	ChatID  string
	Cursor  string
	Limit   int
}
