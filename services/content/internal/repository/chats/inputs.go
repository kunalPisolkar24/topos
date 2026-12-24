package chats

type ListChatsInput struct {
	OwnerID string
	Cursor  string
	Limit   int
}

type ChatHistoryInput struct {
	OwnerID string
	ChatID  string
	Cursor  string
	Limit   int
}
