export type MessageRole = "user" | "assistant"

export type ChatModel = "spark" | "flare"

export type AnalysisLabel = "AI" | "Human"

export type HighlightTone = "plain" | AnalysisLabel

export type AnalysisStatus = "running" | "completed" | "failed" | "cancelled"

export type AnalysisErrorKind = "usage_limit_exceeded" | "rate_limited"
