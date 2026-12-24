package chats

const (
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
)

// Bounds and limit clamps the contract's validation enforces; the RAG
// contract names no maximums, so these numbers are this repo's recorded
// decisions.
const (
	MaxTitleLen   = 200
	MaxContentLen = 100000
	// MaxCitedPostIDs caps the posts one assistant answer may cite. It
	// leaves headroom over the retrieval topK the AI side runs with.
	MaxCitedPostIDs = 10

	DefaultHistoryLimit = 50
	MaxHistoryLimit     = 200
	DefaultChatsLimit   = 50
	MaxChatsLimit       = 200
)
