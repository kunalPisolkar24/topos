import type {
  AnalysisErrorKind,
  AnalysisLabel,
  AnalysisStatus,
  ChatModel,
  HighlightTone,
  MessageRole,
} from "@/features/chat/types"

export interface AnalysisScore {
  ai: number
  human: number
}

export interface AnalysisHighlightSpan {
  charStart: number
  charEnd: number
  aiConfidence: number
  label: AnalysisLabel
}

export interface AnalysisResult {
  model: ChatModel
  label: AnalysisLabel
  confidence: number
  scores: AnalysisScore
  highlights: AnalysisHighlightSpan[]
}

export interface StreamingAnalysisProgress {
  model: ChatModel
  processedChunks: number
  totalChunks: number
  totalChars?: number
}

export interface ChatMessage {
  id: string
  role: MessageRole
  content: string
  analysis?: AnalysisResult
  sourceMessageId?: string
  status?: AnalysisStatus
  progress?: StreamingAnalysisProgress
  error?: string
  errorKind?: AnalysisErrorKind
}

export interface MessageSubmission {
  text: string
  model: ChatModel
}

export interface RetrySubmission {
  assistantMessageId: string
  sourceMessageId: string
  text: string
  model: ChatModel
}

export interface HighlightedTextSegment {
  text: string
  tone: HighlightTone
  aiConfidence?: number
}
