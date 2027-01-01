import type { StreamingAnalysisProgress } from "@/features/chat/interfaces"
import type { AnalysisErrorKind, AnalysisStatus, ChatModel } from "@/features/chat/types"

export interface AnalysisProgressCardProps {
  progress: StreamingAnalysisProgress
}

export interface ProgressHeaderProps {
  model: ChatModel
}

export interface ProgressMeterProps {
  processedChunks: number
  totalChunks: number
}

export interface ProgressStatusProps {
  progress: StreamingAnalysisProgress
}

export interface AnalysisErrorCardProps {
  status: Extract<AnalysisStatus, "failed" | "cancelled">
  error?: string
  errorKind?: AnalysisErrorKind
  onRetry?: () => void
  isRetryDisabled?: boolean
}
