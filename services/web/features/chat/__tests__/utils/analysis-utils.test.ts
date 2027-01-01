import { describe, expect, it } from "vitest"

import type { ChatMessage } from "@/features/chat/interfaces"
import type { AnalysisStreamEvent } from "@/features/chat/services/analysis/types"
import {
  applyAnalysisEvent,
  createRunningAssistantMessage,
  failAnalysisMessage,
} from "@/features/chat/utils/analysis/apply-analysis-event"
import { buildHighlightedTextSegments } from "@/features/chat/utils/analysis/highlighted-text"
import { parseAnalysisStreamEvent } from "@/features/chat/utils/analysis/parse-analysis-stream-event"
import { progressFraction } from "@/features/chat/utils/analysis/progress-fraction"
import { progressStatusText } from "@/features/chat/utils/analysis/progress-status-text"

describe("parseAnalysisStreamEvent", () => {
  it.each(["accepted", "started", "progress", "final", "error"])("accepts %s events", (type) => {
    expect(parseAnalysisStreamEvent(JSON.stringify({ type }))).toEqual({ type })
  })

  it.each([
    "",
    "not-json",
    "{broken",
    "null",
    '"started"',
    "42",
    "[]",
    "{}",
    '{"type":42}',
    '{"type":"unknown"}',
    '{"type":"STARTED"}',
  ])("returns null for %j", (line) => {
    expect(parseAnalysisStreamEvent(line)).toBeNull()
  })
})

describe("progressFraction", () => {
  it.each([
    [0, 0, 0],
    [5, 0, 0],
    [1, -2, 0],
    [0, 10, 0],
    [5, 10, 0.5],
    [10, 10, 1],
    [15, 10, 1],
    [-1, 10, 0],
  ])("%s/%s is %s", (processed, total, expected) => {
    expect(progressFraction(processed, total)).toBe(expected)
  })
})

describe("progressStatusText", () => {
  it("covers every stage", () => {
    expect(progressStatusText(0, 0)).toBe("Starting analysis…")
    expect(progressStatusText(0, 4)).toBe("Preparing 4 chunks…")
    expect(progressStatusText(2, 4)).toBe("Analyzing chunk 2 of 4…")
    expect(progressStatusText(4, 4)).toBe("Finalizing analysis…")
    expect(progressStatusText(9, 4)).toBe("Finalizing analysis…")
  })
})

const baseMessage: ChatMessage = {
  id: "a1",
  role: "assistant",
  content: "",
  sourceMessageId: "u1",
  status: "running",
  progress: { model: "flare", processedChunks: 1, totalChunks: 4, totalChars: 400 },
  error: "stale",
  errorKind: "rate_limited",
}

describe("applyAnalysisEvent", () => {
  it("createRunningAssistantMessage builds a zeroed running message", () => {
    expect(createRunningAssistantMessage("a9", "u9", "spark")).toEqual({
      id: "a9",
      role: "assistant",
      content: "",
      sourceMessageId: "u9",
      status: "running",
      progress: { model: "spark", processedChunks: 0, totalChunks: 0 },
    })
  })

  it("accepted returns the same message", () => {
    const event: AnalysisStreamEvent = { type: "accepted", chatId: "c1", userMessageId: "u1" }
    expect(applyAnalysisEvent(baseMessage, event)).toBe(baseMessage)
  })

  it("started resets progress and keeps the existing model", () => {
    const result = applyAnalysisEvent(baseMessage, { type: "started", totalChunks: 8, totalChars: 900 })
    expect(result).toMatchObject({
      status: "running",
      progress: { model: "flare", processedChunks: 0, totalChunks: 8, totalChars: 900 },
    })
  })

  it("started defaults the model to spark when absent", () => {
    const bare: ChatMessage = { id: "a2", role: "assistant", content: "", status: "running" }
    const result = applyAnalysisEvent(bare, { type: "started", totalChunks: 3, totalChars: 30 })
    expect(result.progress?.model).toBe("spark")
  })

  it("progress advances counters and preserves totalChars", () => {
    const result = applyAnalysisEvent(baseMessage, {
      type: "progress",
      processedChunks: 3,
      totalChunks: 4,
    })
    expect(result.progress).toEqual({
      model: "flare",
      processedChunks: 3,
      totalChunks: 4,
      totalChars: 400,
    })
  })

  it("final completes the message and clears error state", () => {
    const finalResult = {
      model: "flare" as const,
      label: "AI" as const,
      confidence: 0.9,
      scores: { ai: 0.9, human: 0.1 },
      highlights: [],
    }
    const result = applyAnalysisEvent(baseMessage, { type: "final", result: finalResult })
    expect(result.status).toBe("completed")
    expect(result.analysis).toBe(finalResult)
    expect(result.progress).toBeUndefined()
    expect(result.error).toBeUndefined()
    expect(result.errorKind).toBeUndefined()
  })

  it("error fails the message with the event payload", () => {
    const result = applyAnalysisEvent(baseMessage, {
      type: "error",
      message: "boom",
      kind: "usage_limit_exceeded",
    })
    expect(result).toMatchObject({ status: "failed", error: "boom", errorKind: "usage_limit_exceeded" })
  })

  it("failAnalysisMessage sets status/error/kind", () => {
    expect(failAnalysisMessage(baseMessage, "cancelled")).toMatchObject({
      status: "cancelled",
      error: undefined,
      errorKind: undefined,
    })
    expect(failAnalysisMessage(baseMessage, "failed", "nope")).toMatchObject({
      status: "failed",
      error: "nope",
    })
  })
})

describe("buildHighlightedTextSegments", () => {
  const span = (charStart: number, charEnd: number, label: "AI" | "Human" = "AI") => ({
    charStart,
    charEnd,
    aiConfidence: 0.9,
    label,
  })

  it("returns [] for empty source text", () => {
    expect(buildHighlightedTextSegments("", [span(0, 1)])).toEqual([])
  })

  it("returns one plain segment with no highlights", () => {
    expect(buildHighlightedTextSegments("hello", [])).toEqual([{ text: "hello", tone: "plain" }])
  })

  it("splits plain and highlighted runs", () => {
    expect(buildHighlightedTextSegments("hello world", [span(6, 11)])).toEqual([
      { text: "hello ", tone: "plain" },
      { text: "world", tone: "AI", aiConfidence: 0.9 },
    ])
  })

  it("keeps whitespace inside a highlight plain", () => {
    expect(buildHighlightedTextSegments("a  b ", [span(1, 5)])).toEqual([
      { text: "a", tone: "plain" },
      { text: "  ", tone: "plain" },
      { text: "b", tone: "AI", aiConfidence: 0.9 },
      { text: " ", tone: "plain" },
    ])
  })

  it("keeps newlines inside a highlight plain", () => {
    const segments = buildHighlightedTextSegments("x\na\nb\ny", [span(2, 5)])
    expect(segments).toEqual([
      { text: "x\n", tone: "plain" },
      { text: "a", tone: "AI", aiConfidence: 0.9 },
      { text: "\n", tone: "plain" },
      { text: "b", tone: "AI", aiConfidence: 0.9 },
      { text: "\ny", tone: "plain" },
    ])
  })

  it("sorts, clamps and drops empty highlights", () => {
    expect(buildHighlightedTextSegments("abcdef", [span(4, 99), span(-3, 2), span(3, 3)])).toEqual([
      { text: "ab", tone: "AI", aiConfidence: 0.9 },
      { text: "cd", tone: "plain" },
      { text: "ef", tone: "AI", aiConfidence: 0.9 },
    ])
  })

  it("ignores the overlapping tail of a later highlight", () => {
    expect(buildHighlightedTextSegments("abcdefgh", [span(0, 5), span(3, 8, "Human")])).toEqual([
      { text: "abcde", tone: "AI", aiConfidence: 0.9 },
      { text: "fgh", tone: "Human", aiConfidence: 0.9 },
    ])
  })

  it("treats a whitespace-only highlight as plain text", () => {
    expect(buildHighlightedTextSegments("a  b", [span(1, 3)])).toEqual([
      { text: "a", tone: "plain" },
      { text: "  ", tone: "plain" },
      { text: "b", tone: "plain" },
    ])
  })
})
