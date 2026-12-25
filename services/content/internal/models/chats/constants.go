package chats

const (
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
)

const (
	MaxTitleLen     = 200
	MaxContentLen   = 100000
	MaxCitedPostIDs = 10

	DefaultHistoryLimit = 50
	MaxHistoryLimit     = 200
	DefaultChatsLimit   = 50
	MaxChatsLimit       = 200
)
