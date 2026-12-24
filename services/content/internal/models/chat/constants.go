package chat

const (
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
)

const (
	ModelSpark Model = "spark"
	ModelFlare Model = "flare"
)

const (
	StateRunning   AnalysisState = "running"
	StateCompleted AnalysisState = "completed"
	StateFailed    AnalysisState = "failed"
	StateCancelled AnalysisState = "cancelled"
)

const (
	LabelAI    Label = "ai"
	LabelHuman Label = "human"
)

// Bounds and limit clamps the contract's validation enforces; the spec names
// no maximums, so these numbers are this repo's recorded decisions.
const (
	MaxTitleLen   = 200
	MaxContentLen = 100000

	DefaultHistoryLimit = 50
	MaxHistoryLimit     = 200
	DefaultChatsLimit   = 50
	MaxChatsLimit       = 200
)
