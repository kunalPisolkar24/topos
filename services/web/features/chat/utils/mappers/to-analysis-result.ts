import type { InferenceDetectionResult, SavedAnalysisResult } from "@/lib/users/types"

import type { AnalysisResult } from "@/features/chat/interfaces"
import { clampScore } from "@/features/chat/utils/formatting"

function fromPercentage(value: number | undefined): number {
  return clampScore((value ?? 0) / 100)
}

export function toAnalysisResult(result: InferenceDetectionResult): AnalysisResult {
  const ai = fromPercentage(result.aiConfidence)
  const human = fromPercentage(result.humanConfidence)
  const label = result.isAiGenerated ? "AI" : "Human"

  return {
    model: result.modelId === "flare" ? "flare" : "spark",
    label,
    confidence: fromPercentage(result.confidenceScore),
    scores: { ai, human },
    highlights: (result.highlightSpans ?? []).map((span) => {
      const aiConfidence = fromPercentage(span.aiConfidence)
      return {
        charStart: span.charStart ?? 0,
        charEnd: span.charEnd ?? 0,
        aiConfidence,
        label: aiConfidence >= 0.5 ? "AI" : "Human",
      }
    }),
  }
}

export function toSavedAnalysisResult(result: AnalysisResult): SavedAnalysisResult {
  return {
    label: result.label === "AI" ? "LABEL_AI" : "LABEL_HUMAN",
    confidence: result.confidence,
    scores: result.scores,
    highlights: result.highlights.map((highlight) => ({
      charStart: highlight.charStart,
      charEnd: highlight.charEnd,
      aiConfidence: highlight.aiConfidence,
      label: highlight.label === "AI" ? "LABEL_AI" : "LABEL_HUMAN",
    })),
  }
}
