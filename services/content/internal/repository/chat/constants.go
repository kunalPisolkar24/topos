package chat

const (
	chatsCollection    = "chats"
	messagesCollection = "messages"
)

// writeAttempts bounds the read-insert race on the analysis upsert.
const writeAttempts = 3
