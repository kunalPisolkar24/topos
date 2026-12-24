package services

import "time"

type SaveUserMessageInput struct {
	OwnerID   string
	ChatID    string
	MessageID string
	Content   string
	CreatedAt time.Time
}

type SaveAssistantMessageInput struct {
	OwnerID      string
	ChatID       string
	MessageID    string
	Content      string
	CitedPostIDs []string
	CreatedAt    time.Time
}

type GetChatHistoryInput struct {
	OwnerID string
	ChatID  string
	Cursor  string
	Limit   int
}
