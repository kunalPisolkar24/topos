import type { AnalysisStreamEvent } from "@/features/chat/services/analysis/types"

const EVENT_TYPES = new Set(["accepted", "started", "progress", "final", "error"])

export function parseAnalysisStreamEvent(line: string): AnalysisStreamEvent | null {
  let parsed: unknown
  try {
    parsed = JSON.parse(line)
  } catch {
    return null
  }

  if (
    parsed === null ||
    typeof parsed !== "object" ||
    !("type" in parsed) ||
    typeof parsed.type !== "string" ||
    !EVENT_TYPES.has(parsed.type)
  ) {
    return null
  }

  return parsed as AnalysisStreamEvent
}
