package chat

type Model string

type AnalysisState string

type Label string

type Analysis struct {
	State           AnalysisState   `bson:"state"`
	Model           Model           `bson:"model"`
	SourceMessageID string          `bson:"source_message_id"`
	Error           string          `bson:"error,omitempty"`
	Result          *AnalysisResult `bson:"result,omitempty"`
}

type AnalysisResult struct {
	Label      Label          `bson:"label"`
	Confidence float64        `bson:"confidence"`
	Scores     Scores         `bson:"scores"`
	Highlights []Highlight    `bson:"highlights"`
	Raw        map[string]any `bson:"raw,omitempty"`
}

type Scores struct {
	AI    float64 `bson:"ai"`
	Human float64 `bson:"human"`
}

type Highlight struct {
	CharStart    int32   `bson:"char_start"`
	CharEnd      int32   `bson:"char_end"`
	AIConfidence float64 `bson:"ai_confidence"`
	Label        Label   `bson:"label"`
}
