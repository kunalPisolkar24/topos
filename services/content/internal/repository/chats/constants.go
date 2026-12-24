package chats

const (
	chatsCollection    = "chats"
	messagesCollection = "messages"
)

// writeAttempts bounds the read-insert race on the assistant upsert.
const writeAttempts = 3
