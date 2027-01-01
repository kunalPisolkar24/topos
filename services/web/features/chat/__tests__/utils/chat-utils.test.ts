import { describe, expect, it } from "vitest"

import type { ChatMessage } from "@/features/chat/interfaces"
import type { StoredMessage } from "@/lib/users/types"
import { appendTextWithLimit } from "@/features/chat/utils/chat/append-text"
import { chatRoute, isActiveChatRoute } from "@/features/chat/utils/chat/chat-route"
import { titleCharacterCount, toValidChatTitle } from "@/features/chat/utils/chat/chat-title"
import { displayTitle } from "@/features/chat/utils/chat/display-title"
import { findRetrySubmission } from "@/features/chat/utils/chat/find-retry-submission"
import { buildMessageContentById } from "@/features/chat/utils/chat/message-content-by-id"
import { clampScore, formatPercentage, getModelDisplayName } from "@/features/chat/utils/formatting"
import { mapChatListPages } from "@/features/chat/utils/mappers/map-chat-list-pages"
import { toAnalysisResult, toSavedAnalysisResult } from "@/features/chat/utils/mappers/to-analysis-result"
import { toChatMessage } from "@/features/chat/utils/mappers/to-chat-message"

describe("appendTextWithLimit", () => {
  it("joins with a blank line only when both sides are present", () => {
    expect(appendTextWithLimit("a", "b", 100)).toBe("a\n\nb")
    expect(appendTextWithLimit("", "b", 100)).toBe("b")
    expect(appendTextWithLimit("a", "", 100)).toBe("a")
  })

  it("truncates to the limit", () => {
    expect(appendTextWithLimit("abcd", "efgh", 5)).toBe("abcd\n")
  })
})

describe("chatRoute / isActiveChatRoute", () => {
  it("builds and matches routes", () => {
    expect(chatRoute("c1")).toBe("/chat/c1")
    expect(isActiveChatRoute("/chat/c1", "c1")).toBe(true)
    expect(isActiveChatRoute("/chat/c2", "c1")).toBe(false)
    expect(isActiveChatRoute(null, "c1")).toBe(false)
  })
})

describe("chat titles", () => {
  it("counts trimmed code points", () => {
    expect(titleCharacterCount("  abc  ")).toBe(3)
    expect(titleCharacterCount("a😀b")).toBe(3)
  })

  it("accepts and trims valid titles, rejects empty/overlong", () => {
    expect(toValidChatTitle("  hello ")).toBe("hello")
    expect(toValidChatTitle("   ")).toBeNull()
    expect(toValidChatTitle("a".repeat(200))).toHaveLength(200)
    expect(toValidChatTitle("a".repeat(201))).toBeNull()
    expect(toValidChatTitle("😀".repeat(201))).toBeNull()
  })
})

describe("displayTitle", () => {
  it("truncates beyond 50 runes with an ellipsis", () => {
    const exact = "a".repeat(50)
    expect(displayTitle(exact)).toBe(exact)
    expect(displayTitle("a".repeat(51))).toBe(`${"a".repeat(50)}…`)
    const unicode = displayTitle("😀".repeat(51))
    expect([...unicode]).toHaveLength(51)
    expect(displayTitle("short")).toBe("short")
  })
})

describe("formatting", () => {
  it("clamps scores into [0, 1]", () => {
    expect(clampScore(-0.5)).toBe(0)
    expect(clampScore(0.25)).toBe(0.25)
    expect(clampScore(2)).toBe(1)
  })

  it("formats clamped rounded percentages", () => {
    expect(formatPercentage(0)).toBe("0%")
    expect(formatPercentage(0.666)).toBe("67%")
    expect(formatPercentage(1.4)).toBe("100%")
    expect(formatPercentage(-1)).toBe("0%")
  })

  it("names models", () => {
    expect(getModelDisplayName("spark")).toBe("Spark")
    expect(getModelDisplayName("flare")).toBe("Flare")
  })
})

describe("buildMessageContentById", () => {
  it("indexes messages by id", () => {
    const messages = [
      { id: "1", content: "one" },
      { id: "2", content: "two" },
    ] as ChatMessage[]
    expect(buildMessageContentById(messages)).toEqual(
      new Map([
        ["1", "one"],
        ["2", "two"],
      ]),
    )
    expect(buildMessageContentById([])).toEqual(new Map())
  })
})

describe("findRetrySubmission", () => {
  const source: ChatMessage = { id: "u1", role: "user", content: "orig text" }
  const failed: ChatMessage = {
    id: "a1",
    role: "assistant",
    content: "",
    sourceMessageId: "u1",
    status: "failed",
    progress: { model: "flare", processedChunks: 0, totalChunks: 0 },
  }

  it("returns the submission for a failed assistant message", () => {
    expect(findRetrySubmission([source, failed], "a1")).toEqual({
      assistantMessageId: "a1",
      sourceMessageId: "u1",
      text: "orig text",
      model: "flare",
    })
    expect(findRetrySubmission([source, { ...failed, status: "cancelled" }], "a1")).not.toBeNull()
  })

  it.each([
    [[source, failed], "missing"],
    [[source, failed], "u1"],
    [[source, { ...failed, status: "completed" }], "a1"],
    [[source, { ...failed, status: "running" }], "a1"],
    [[source, { ...failed, sourceMessageId: undefined }], "a1"],
    [[source, { ...failed, progress: undefined }], "a1"],
    [[failed], "a1"],
    [[{ ...source, content: "" }, failed], "a1"],
  ])("returns null for %#", (messages, id) => {
    expect(findRetrySubmission(messages as ChatMessage[], id as string)).toBeNull()
  })
})

describe("mapChatListPages", () => {
  it("returns undefined unchanged", () => {
    expect(mapChatListPages(undefined, (chats) => chats)).toBeUndefined()
  })

  it("maps every page and preserves other fields", () => {
    const data = {
      pages: [
        { chats: [{ id: "1", title: "a", updatedAt: null }], nextCursor: "c" },
        { chats: [], nextCursor: "" },
      ],
      pageParams: ["", "c"],
    }
    const mapped = mapChatListPages(data as never, (chats) =>
      chats.map((chat) => ({ ...chat, title: chat.title.toUpperCase() })),
    )
    expect(mapped?.pages[0]?.chats[0]?.title).toBe("A")
    expect(mapped?.pages).toHaveLength(2)
    expect(mapped?.pageParams).toEqual(["", "c"])
  })
})

describe("toAnalysisResult / toSavedAnalysisResult", () => {
  it("converts percentages, clamps, defaults model and derives labels", () => {
    const result = toAnalysisResult({
      modelId: "flare",
      isAiGenerated: true,
      confidenceScore: 120,
      aiConfidence: 80,
      humanConfidence: undefined,
      highlightSpans: [{ charStart: 1, charEnd: 5, aiConfidence: 60 }, {}],
    })
    expect(result).toEqual({
      model: "flare",
      label: "AI",
      confidence: 1,
      scores: { ai: 0.8, human: 0 },
      highlights: [
        { charStart: 1, charEnd: 5, aiConfidence: 0.6, label: "AI" },
        { charStart: 0, charEnd: 0, aiConfidence: 0, label: "Human" },
      ],
    })
  })

  it("falls back to spark/Human and tolerates missing spans", () => {
    const result = toAnalysisResult({})
    expect(result.model).toBe("spark")
    expect(result.label).toBe("Human")
    expect(result.highlights).toEqual([])
  })

  it("serializes labels for storage", () => {
    expect(
      toSavedAnalysisResult({
        model: "spark",
        label: "Human",
        confidence: 0.4,
        scores: { ai: 0.4, human: 0.6 },
        highlights: [{ charStart: 0, charEnd: 2, aiConfidence: 0.3, label: "Human" }],
      }),
    ).toEqual({
      label: "LABEL_HUMAN",
      confidence: 0.4,
      scores: { ai: 0.4, human: 0.6 },
      highlights: [{ charStart: 0, charEnd: 2, aiConfidence: 0.3, label: "LABEL_HUMAN" }],
    })
    expect(
      toSavedAnalysisResult({
        model: "spark",
        label: "AI",
        confidence: 1,
        scores: { ai: 1, human: 0 },
        highlights: [],
      }).label,
    ).toBe("LABEL_AI")
  })
})

describe("toChatMessage", () => {
  it.each([[{}], [{ id: "1", role: "ROLE_SYSTEM" }], [{ id: "1" }]])(
    "returns null for %#",
    (message) => {
    expect(toChatMessage(message as StoredMessage)).toBeNull()
  })

  it("maps user messages plainly", () => {
    expect(toChatMessage({ id: "1", role: "ROLE_USER", content: "hi" })).toEqual({
      id: "1",
      role: "user",
      content: "hi",
    })
    expect(toChatMessage({ id: "1", role: "ROLE_USER" })?.content).toBe("")
  })

  it("maps a completed assistant analysis", () => {
    const message = toChatMessage({
      id: "a1",
      role: "ROLE_ASSISTANT",
      content: "",
      analysis: {
        state: "ANALYSIS_STATE_COMPLETED",
        model: "MODEL_FLARE",
        sourceMessageId: "u1",
        result: {
          label: "LABEL_AI",
          confidence: 1.5,
          scores: { ai: 0.9 },
          highlights: [{ charStart: 1, label: "LABEL_AI" }],
        },
      },
    })
    expect(message).toMatchObject({
      status: "completed",
      sourceMessageId: "u1",
      progress: undefined,
      analysis: {
        model: "flare",
        label: "AI",
        confidence: 1,
        scores: { ai: 0.9, human: 0 },
        highlights: [{ charStart: 1, charEnd: 0, aiConfidence: 0, label: "AI" }],
      },
    })
  })

  it("maps running/failed states to progress or error", () => {
    const running = toChatMessage({
      id: "a1",
      role: "ROLE_ASSISTANT",
      analysis: { state: "ANALYSIS_STATE_RUNNING", model: "MODEL_SPARK", error: "" },
    })
    expect(running?.status).toBe("running")
    expect(running?.progress).toEqual({ model: "spark", processedChunks: 0, totalChunks: 0 })
    expect(running?.error).toBeUndefined()
    expect(running?.analysis).toBeUndefined()

    const failed = toChatMessage({
      id: "a1",
      role: "ROLE_ASSISTANT",
      analysis: { state: "ANALYSIS_STATE_FAILED", error: "nope" },
    })
    expect(failed?.error).toBe("nope")
    expect(failed?.progress).toBeUndefined()
  })

  it("handles missing analysis and unknown states", () => {
    expect(toChatMessage({ id: "a1", role: "ROLE_ASSISTANT" })).toMatchObject({
      role: "assistant",
      status: undefined,
      analysis: undefined,
      progress: undefined,
    })
    const unknown = toChatMessage({
      id: "a1",
      role: "ROLE_ASSISTANT",
      analysis: { state: "ANALYSIS_STATE_WHATEVER", model: "MODEL_FLARE" },
    })
    expect(unknown?.status).toBeUndefined()
  })
})
