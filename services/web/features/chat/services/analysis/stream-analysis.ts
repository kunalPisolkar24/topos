import type {
  AnalysisStreamEvent,
  StreamAnalysisInput,
} from "@/features/chat/services/analysis/types"
import { ANALYSIS_UNAVAILABLE_MESSAGE } from "@/features/chat/services/analysis/errors"
import { parseAnalysisStreamEvent } from "@/features/chat/utils/analysis/parse-analysis-stream-event"

const ANALYZE_STREAM_ENDPOINT = "/api/chat/analyze/stream"

export async function* streamAnalysis(
  submission: StreamAnalysisInput,
  signal: AbortSignal,
): AsyncGenerator<AnalysisStreamEvent> {
  let response: Response
  try {
    response = await fetch(ANALYZE_STREAM_ENDPOINT, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        text: submission.text,
        model: submission.model,
        chatId: submission.chatId,
        userMessageId: submission.userMessageId,
        assistantMessageId: submission.assistantMessageId,
      }),
      signal,
    })
  } catch (error) {
    if (signal.aborted) throw error
    throw new Error(ANALYSIS_UNAVAILABLE_MESSAGE)
  }

  if (!response.ok) {
    const payload: unknown = await response.json().catch(() => null)
    const message =
      payload !== null &&
      typeof payload === "object" &&
      "error" in payload &&
      typeof payload.error === "string"
        ? payload.error
        : ANALYSIS_UNAVAILABLE_MESSAGE
    throw new Error(message)
  }

  if (!response.body) {
    throw new Error(ANALYSIS_UNAVAILABLE_MESSAGE)
  }

  const reader = response.body.getReader()
  const decoder = new TextDecoder()
  let buffer = ""

  try {
    for (;;) {
      const { done, value } = await reader.read()
      if (done) break

      buffer += decoder.decode(value, { stream: true })
      const lines = buffer.split("\n")
      buffer = lines.pop() ?? ""

      for (const line of lines) {
        if (!line.trim()) continue
        const event = parseAnalysisStreamEvent(line)
        if (event) yield event
      }
    }
  } finally {
    reader.releaseLock()
  }

  if (buffer.trim()) {
    const event = parseAnalysisStreamEvent(buffer)
    if (event) yield event
  }
}
