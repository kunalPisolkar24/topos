import type { StoredMessage } from "@/lib/users/types"

import type { AnalysisResult, ChatMessage } from "@/features/chat/interfaces"
import type { AnalysisLabel, AnalysisStatus, ChatModel } from "@/features/chat/types"
import { clampScore } from "@/features/chat/utils/formatting"

const ANALYSIS_STATUS: Record<string, AnalysisStatus> = {
  ANALYSIS_STATE_RUNNING: "running",
  ANALYSIS_STATE_COMPLETED: "completed",
  ANALYSIS_STATE_FAILED: "failed",
  ANALYSIS_STATE_CANCELLED: "cancelled",
}

function toModel(value: string | undefined): ChatModel {
  return value === "MODEL_FLARE" ? "flare" : "spark"
}

function toLabel(value: string | undefined): AnalysisLabel {
  return value === "LABEL_AI" ? "AI" : "Human"
}

function toAnalysisResult(message: StoredMessage): AnalysisResult | undefined {
  const result = message.analysis?.result
  if (!result) return undefined

  return {
    model: toModel(message.analysis?.model),
    label: toLabel(result.label),
    confidence: clampScore(result.confidence ?? 0),
    scores: {
      ai: clampScore(result.scores?.ai ?? 0),
      human: clampScore(result.scores?.human ?? 0),
    },
    highlights: (result.highlights ?? []).map((highlight) => ({
      charStart: highlight.charStart ?? 0,
      charEnd: highlight.charEnd ?? 0,
      aiConfidence: clampScore(highlight.aiConfidence ?? 0),
      label: toLabel(highlight.label),
    })),
  }
}

export function toChatMessage(message: StoredMessage): ChatMessage | null {
  if (!message.id) return null
  if (message.role !== "ROLE_USER" && message.role !== "ROLE_ASSISTANT") return null

  const base: ChatMessage = {
    id: message.id,
    role: message.role === "ROLE_USER" ? "user" : "assistant",
    content: message.content ?? "",
  }

  if (message.role === "ROLE_USER") return base

  const analysis = message.analysis
  const status = analysis?.state ? ANALYSIS_STATUS[analysis.state] : undefined
  const model = toModel(analysis?.model)

  return {
    ...base,
    sourceMessageId: analysis?.sourceMessageId,
    status,
    analysis: status === "completed" ? toAnalysisResult(message) : undefined,
    progress:
      status && status !== "completed" && analysis?.model
        ? { model, processedChunks: 0, totalChunks: 0 }
        : undefined,
    error: analysis?.error || undefined,
  }
}
