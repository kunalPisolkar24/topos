// @vitest-environment node
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"

import { POST } from "@/app/api/chat/analyze/stream/route"
import {
  analyzeDocument,
  createChat,
  getChatHistory,
  saveAnalysisMessage,
  saveUserMessage,
} from "@/lib/users/client"
import { UsersServiceError } from "@/lib/users/errors"
import { makeRequest, parseNdjson } from "@/__tests__/support/api-request"

const mocks = vi.hoisted(() => ({
  getToken: vi.fn(async (): Promise<{ sessionId: string } | null> => ({ sessionId: "sess-1" })),
  logError: vi.fn(),
  logWarn: vi.fn(),
  logDebug: vi.fn(),
}))

vi.mock("next-auth/jwt", () => ({ getToken: mocks.getToken }))

vi.mock("@/lib/users/client", () => ({
  createChat: vi.fn(),
  getChatHistory: vi.fn(),
  saveUserMessage: vi.fn(),
  saveAnalysisMessage: vi.fn(),
  analyzeDocument: vi.fn(),
}))

vi.mock("@/lib/observability/logger", () => ({
  getLogger: () => ({ error: mocks.logError, warn: mocks.logWarn, debug: mocks.logDebug, info: vi.fn() }),
}))

const VALID_TEXT = "a".repeat(400)
const inferenceResult = {
  modelId: "spark",
  isAiGenerated: true,
  confidenceScore: 90,
  aiConfidence: 90,
  humanConfidence: 10,
  highlightSpans: [{ charStart: 0, charEnd: 5, aiConfidence: 80 }],
}

function happyAnalyze() {
  vi.mocked(analyzeDocument).mockImplementation(async function* () {
    yield { started: { totalChars: 400, totalChunks: 2 } }
    yield { progress: { processedChunks: 1, totalChunks: 2 } }
    yield { result: inferenceResult }
  } as never)
}

function saveOk() {
  vi.mocked(saveUserMessage).mockResolvedValue(undefined)
  vi.mocked(saveAnalysisMessage).mockResolvedValue(undefined)
}

function validBody(overrides: Record<string, unknown> = {}) {
  return {
    text: VALID_TEXT,
    model: "spark",
    chatId: "chat-1",
    userMessageId: "u1",
    assistantMessageId: "a1",
    ...overrides,
  }
}

beforeEach(() => {
  for (const fn of [createChat, getChatHistory, saveUserMessage, saveAnalysisMessage, analyzeDocument]) {
    vi.mocked(fn).mockReset()
  }
  mocks.logError.mockClear()
  mocks.logWarn.mockClear()
  mocks.logDebug.mockClear()
  mocks.getToken.mockResolvedValue({ sessionId: "sess-1" })
  saveOk()
  happyAnalyze()
})

afterEach(() => {
  vi.useRealTimers()
})

describe("POST /api/chat/analyze/stream validation", () => {
  it.each([
    ["invalid json", "junk"],
    ["null body", "null"],
    ["array body", "[]"],
    ["missing text", { model: "spark" }],
    ["non-string text", { text: 1, model: "spark" }],
    ["missing model", { text: VALID_TEXT }],
    ["invalid model", { text: VALID_TEXT, model: "turbo" }],
    ["empty chatId", validBody({ chatId: "" })],
    ["numeric chatId", validBody({ chatId: 5 })],
    ["empty userMessageId", validBody({ userMessageId: "" })],
    ["null assistantMessageId", validBody({ assistantMessageId: null })],
  ])("rejects %s", async (_label, body) => {
    const res = await POST(makeRequest("http://localhost/api/chat/analyze/stream", { body }))
    expect(res.status).toBe(400)
    await expect(res.json()).resolves.toMatchObject({
      error: "A text and model payload is required.",
    })
    expect(createChat).not.toHaveBeenCalled()
  })

  it("rejects unauthenticated requests through withAuth", async () => {
    mocks.getToken.mockResolvedValue(null)
    const res = await POST(makeRequest("http://localhost/api/chat/analyze/stream", { body: validBody() }))
    expect(res.status).toBe(401)
  })

  it("rejects text trimmed-shorter than the minimum", async () => {
    const res = await POST(
      makeRequest("http://localhost/api/chat/analyze/stream", {
        body: validBody({ text: `  ${"a".repeat(299)}  ` }),
      }),
    )
    expect(res.status).toBe(400)
    await expect(res.json()).resolves.toMatchObject({ error: expect.stringContaining("too short") })
  })

  it("rejects text longer than the maximum with 413", async () => {
    const res = await POST(
      makeRequest("http://localhost/api/chat/analyze/stream", {
        body: validBody({ text: "a".repeat(1_000_001) }),
      }),
    )
    expect(res.status).toBe(413)
    await expect(res.json()).resolves.toMatchObject({ error: expect.stringContaining("too large") })
  })
})

describe("happy paths", () => {
  it("existing chat: saves running+completed, streams accepted/started/progress/final", async () => {
    const res = await POST(makeRequest("http://localhost/api/chat/analyze/stream", { body: validBody() }))
    expect(res.status).toBe(200)
    expect(res.headers.get("content-type")).toContain("application/x-ndjson")
    const events = parseNdjson(await res.text())
    expect(events.map((e) => e.type)).toEqual(["accepted", "started", "progress", "final"])
    expect(events[0]).toMatchObject({ chatId: "chat-1", userMessageId: "u1" })
    expect(events[1]).toMatchObject({ totalChars: 400, totalChunks: 2 })
    expect(events[2]).toMatchObject({ processedChunks: 1, totalChunks: 2 })
    expect(events[3]).toMatchObject({ result: { model: "spark", label: "AI", confidence: 0.9 } })

    expect(saveUserMessage).toHaveBeenCalledWith("sess-1", {
      chatId: "chat-1",
      content: VALID_TEXT,
      messageId: "u1",
    })
    expect(createChat).not.toHaveBeenCalled()
    const states = vi.mocked(saveAnalysisMessage).mock.calls.map((c) => (c[1] as { state: string }).state)
    expect(states).toEqual(["ANALYSIS_STATE_RUNNING", "ANALYSIS_STATE_COMPLETED"])
    const completed = vi.mocked(saveAnalysisMessage).mock.calls[1]?.[1] as { result: { label: string } }
    expect(completed.result.label).toBe("LABEL_AI")
  })

  it("defaults started/progress counters from the text length", async () => {
    vi.mocked(analyzeDocument).mockImplementation(async function* () {
      yield { started: {} }
      yield { progress: {} }
      yield { result: inferenceResult }
    } as never)
    const res = await POST(makeRequest("http://localhost/api/chat/analyze/stream", { body: validBody() }))
    const events = parseNdjson(await res.text())
    expect(events[1]).toMatchObject({ totalChars: VALID_TEXT.length, totalChunks: 0 })
    expect(events[2]).toMatchObject({ processedChunks: 0, totalChunks: 0 })
  })

  it("new chat: creates, adopts the server-generated initial message id, and skips re-saving it", async () => {
    vi.mocked(createChat).mockResolvedValue({ id: "new-chat" })
    vi.mocked(getChatHistory).mockResolvedValue({
      messages: [{ id: "srv-user", role: "ROLE_USER", content: VALID_TEXT }],
    } as never)
    const body = validBody()
    delete (body as Record<string, unknown>).chatId
    delete (body as Record<string, unknown>).userMessageId
    delete (body as Record<string, unknown>).assistantMessageId
    const res = await POST(makeRequest("http://localhost/api/chat/analyze/stream", { body }))
    const events = parseNdjson(await res.text())
    expect(events[0]).toMatchObject({ chatId: "new-chat", userMessageId: "srv-user" })
    expect(saveUserMessage).not.toHaveBeenCalled()
    const running = vi.mocked(saveAnalysisMessage).mock.calls[0]?.[1] as { sourceMessageId: string }
    expect(running.sourceMessageId).toBe("srv-user")
  })

  it("new chat without an adoptable initial message saves the user message under a generated id", async () => {
    vi.mocked(createChat).mockResolvedValue({ id: "new-chat" })
    vi.mocked(getChatHistory).mockResolvedValue({ messages: [{ role: "ROLE_ASSISTANT" }] } as never)
    const body = validBody()
    delete (body as Record<string, unknown>).chatId
    const res = await POST(makeRequest("http://localhost/api/chat/analyze/stream", { body }))
    const events = parseNdjson(await res.text())
    expect(events[0]).toMatchObject({ chatId: "new-chat", userMessageId: "u1" })
    expect(saveUserMessage).toHaveBeenCalledWith("sess-1", {
      chatId: "new-chat",
      content: VALID_TEXT,
      messageId: "u1",
    })
  })

  it("new chat with a failing initial lookup logs it and still saves the user message", async () => {
    vi.mocked(createChat).mockResolvedValue({ id: "new-chat" })
    vi.mocked(getChatHistory).mockRejectedValue(new Error("lookup down"))
    const body = validBody()
    delete (body as Record<string, unknown>).chatId
    const res = await POST(makeRequest("http://localhost/api/chat/analyze/stream", { body }))
    const events = parseNdjson(await res.text())
    expect(events[0]).toMatchObject({ chatId: "new-chat", userMessageId: "u1" })
    expect(mocks.logError).toHaveBeenCalledWith(
      expect.objectContaining({ stage: "initial-lookup" }),
      expect.any(String),
    )
    expect(saveUserMessage).toHaveBeenCalled()
  })
})

describe("persistence failures", () => {
  it("generic persistence failure streams PERSISTENCE_FAILED and never analyzes", async () => {
    vi.mocked(saveUserMessage).mockRejectedValue(new Error("db down"))
    const res = await POST(makeRequest("http://localhost/api/chat/analyze/stream", { body: validBody() }))
    const events = parseNdjson(await res.text())
    expect(events).toEqual([{ type: "error", message: "Chat could not be saved. Please try again later." }])
    expect(analyzeDocument).not.toHaveBeenCalled()
    expect(mocks.logError).toHaveBeenCalledWith(expect.objectContaining({ stage: "persistence" }), expect.any(String))
  })

  it("retries a transient rate limit on createChat and then succeeds", async () => {
    vi.useFakeTimers()
    vi.mocked(createChat)
      .mockRejectedValueOnce(new UsersServiceError("resource_exhausted", "slow down"))
      .mockResolvedValueOnce({ id: "chat-9" })
    vi.mocked(getChatHistory).mockResolvedValue({ messages: [] } as never)
    const body = validBody()
    delete (body as Record<string, unknown>).chatId
    const promise = POST(makeRequest("http://localhost/api/chat/analyze/stream", { body }))
    await vi.advanceTimersByTimeAsync(500)
    const res = await promise
    const events = parseNdjson(await res.text())
    expect(events[0]).toMatchObject({ type: "accepted", chatId: "chat-9" })
    expect(createChat).toHaveBeenCalledTimes(2)
  })

  it("exhausts rate-limit retries on persistence and streams the rate-limited error", async () => {
    vi.useFakeTimers()
    vi.mocked(saveUserMessage).mockRejectedValue(new UsersServiceError("resource_exhausted", "slow down"))
    const promise = POST(makeRequest("http://localhost/api/chat/analyze/stream", { body: validBody() }))
    await vi.advanceTimersByTimeAsync(500 + 1500 + 3000 + 4000 + 100)
    const res = await promise
    const events = parseNdjson(await res.text())
    expect(events).toEqual([
      { type: "error", message: "Too many requests. Please wait a moment and try again.", kind: "rate_limited" },
    ])
    expect(saveUserMessage).toHaveBeenCalledTimes(5)
    expect(mocks.logWarn).toHaveBeenCalledWith(expect.objectContaining({ stage: "persistence" }), expect.any(String))
  })

  it("aborts during the retry sleep when the client disconnects", async () => {
    vi.useFakeTimers()
    const controller = new AbortController()
    vi.mocked(saveUserMessage).mockRejectedValue(new UsersServiceError("resource_exhausted", "slow down"))
    const promise = POST(
      makeRequest("http://localhost/api/chat/analyze/stream", { body: validBody(), signal: controller.signal }),
    )
    await vi.advanceTimersByTimeAsync(0)
    controller.abort()
    await vi.advanceTimersByTimeAsync(1000)
    const res = await promise
    expect(await res.text()).toBe("")
    expect(mocks.logDebug).toHaveBeenCalledWith(
      expect.objectContaining({ stage: "persistence" }),
      expect.any(String),
    )
  })

  it("silently returns when persistence throws an AbortError", async () => {
    vi.mocked(saveUserMessage).mockRejectedValue(new DOMException("aborted", "AbortError"))
    const res = await POST(makeRequest("http://localhost/api/chat/analyze/stream", { body: validBody() }))
    expect(await res.text()).toBe("")
    expect(analyzeDocument).not.toHaveBeenCalled()
  })
})

describe("stream errors and terminal saves", () => {
  function analyzeThrows(error: unknown) {
    vi.mocked(analyzeDocument).mockImplementation(async function* () {
      yield { started: { totalChars: 1, totalChunks: 1 } }
      throw error
    } as never)
  }

  it.each([
    [
      new UsersServiceError("failed_precondition", "x"),
      "Model not available. The Spark model is not serving requests right now.",
      undefined,
    ],
    [
      new UsersServiceError("invalid_argument", "x"),
      "The text could not be analyzed. Please check your text and try again.",
      undefined,
    ],
    [
      new UsersServiceError("resource_exhausted", "usage limit exceeded"),
      "Daily usage limit reached. Please try again later.",
      "usage_limit_exceeded",
    ],
    [
      new UsersServiceError("resource_exhausted", "burst"),
      "Too many requests. Please wait a moment and try again.",
      "rate_limited",
    ],
    [new Error("inference exploded"), "inference exploded", undefined],
    ["string failure", "Analysis is temporarily unavailable. Please try again later.", undefined],
  ] as const)("maps stream failure %j", async (error, message, kind) => {
    analyzeThrows(error)
    const res = await POST(makeRequest("http://localhost/api/chat/analyze/stream", { body: validBody() }))
    const events = parseNdjson(await res.text())
    const last = events.at(-1)
    expect(last?.type).toBe("error")
    expect(last?.message).toBe(message)
    expect(last?.kind).toBe(kind)

    const states = vi.mocked(saveAnalysisMessage).mock.calls.map((c) => (c[1] as { state: string }).state)
    expect(states).toEqual(["ANALYSIS_STATE_RUNNING", "ANALYSIS_STATE_FAILED"])
    const failed = vi.mocked(saveAnalysisMessage).mock.calls.at(-1)?.[1] as { error: string }
    expect(failed.error).toBe(message)
  })

  it("names the flare model in the unavailable message", async () => {
    analyzeThrows(new UsersServiceError("failed_precondition", "x"))
    const res = await POST(
      makeRequest("http://localhost/api/chat/analyze/stream", { body: validBody({ model: "flare" }) }),
    )
    const events = parseNdjson(await res.text())
    expect(events.at(-1)?.message).toContain("Flare model")
    const running = vi.mocked(saveAnalysisMessage).mock.calls[0]?.[1] as { model: string }
    expect(running.model).toBe("MODEL_FLARE")
  })

  it("still streams final when the terminal save fails generically", async () => {
    vi.mocked(saveAnalysisMessage)
      .mockResolvedValueOnce(undefined)
      .mockRejectedValueOnce(new Error("db down"))
    const res = await POST(makeRequest("http://localhost/api/chat/analyze/stream", { body: validBody() }))
    const events = parseNdjson(await res.text())
    expect(events.map((e) => e.type)).toEqual(["accepted", "started", "progress", "final"])
    expect(mocks.logError).toHaveBeenCalledWith(
      expect.objectContaining({ stage: "terminal-save" }),
      expect.any(String),
    )
  })

  it("logs a rate-limited terminal save after retrying it", async () => {
    vi.useFakeTimers()
    vi.mocked(saveAnalysisMessage)
      .mockResolvedValueOnce(undefined)
      .mockRejectedValue(new UsersServiceError("resource_exhausted", "slow down"))
    const promise = POST(makeRequest("http://localhost/api/chat/analyze/stream", { body: validBody() }))
    await vi.advanceTimersByTimeAsync(500 + 1500 + 3000 + 4000 + 100)
    const res = await promise
    const events = parseNdjson(await res.text())
    expect(events.at(-1)?.type).toBe("final")
    expect(mocks.logWarn).toHaveBeenCalledWith(
      expect.objectContaining({ stage: "terminal-save" }),
      expect.any(String),
    )
  })
})

describe("stream cancellation by the reader", () => {
  it("marks the stream closed when the client cancels the response body", async () => {
    const gate = { promise: null as unknown as Promise<void>, resolve: () => {} }
    gate.promise = new Promise<void>((resolve) => {
      gate.resolve = resolve
    })
    vi.mocked(analyzeDocument).mockImplementation(async function* () {
      yield { started: { totalChars: 1, totalChunks: 1 } }
      await gate.promise
      yield {
        type: "final",
        result: {
          modelId: "spark",
          isAiGenerated: false,
          confidenceScore: 10,
          aiConfidence: 10,
          humanConfidence: 90,
        },
      }
    } as never)
    const res = await POST(makeRequest("http://localhost/api/chat/analyze/stream", { body: validBody() }))
    const reader = res.body!.getReader()
    const decoder = new TextDecoder()
    let text = ""
    while (!text.includes('"started"')) {
      const { value, done } = await reader.read()
      if (done) break
      text += decoder.decode(value)
    }
    expect(text).toContain('"accepted"')
    await reader.cancel()
    gate.resolve()
    await vi.waitFor(() => {
      const states = vi.mocked(saveAnalysisMessage).mock.calls.map(
        (c) => (c[1] as { state: string }).state,
      )
      expect(states).toContain("ANALYSIS_STATE_COMPLETED")
    })
  })
})

describe("client cancellation mid-stream", () => {
  it("marks cancelled when the signal aborts between events", async () => {
    const controller = new AbortController()
    vi.mocked(analyzeDocument).mockImplementation(async function* () {
      yield { started: { totalChars: 1, totalChunks: 1 } }
      controller.abort()
      yield { progress: { processedChunks: 1, totalChunks: 1 } }
    } as never)
    const res = await POST(
      makeRequest("http://localhost/api/chat/analyze/stream", { body: validBody(), signal: controller.signal }),
    )
    const events = parseNdjson(await res.text())
    expect(events.map((e) => e.type)).toEqual(["accepted", "started"])
    const states = vi.mocked(saveAnalysisMessage).mock.calls.map((c) => (c[1] as { state: string }).state)
    expect(states).toEqual(["ANALYSIS_STATE_RUNNING", "ANALYSIS_STATE_CANCELLED"])
    const cancelled = vi.mocked(saveAnalysisMessage).mock.calls.at(-1)?.[1] as { error: string }
    expect(cancelled.error).toBe("Analysis cancelled by user.")
    expect(mocks.logWarn).toHaveBeenCalledWith(expect.objectContaining({ stage: "stream" }), expect.any(String))
  })

  it("marks cancelled when the stream throws an AbortError", async () => {
    vi.mocked(analyzeDocument).mockImplementation(async function* () {
      yield { started: { totalChars: 1, totalChunks: 1 } }
      throw new DOMException("aborted", "AbortError")
    } as never)
    const res = await POST(makeRequest("http://localhost/api/chat/analyze/stream", { body: validBody() }))
    const events = parseNdjson(await res.text())
    expect(events.map((e) => e.type)).toEqual(["accepted", "started"])
    const states = vi.mocked(saveAnalysisMessage).mock.calls.map((c) => (c[1] as { state: string }).state)
    expect(states).toEqual(["ANALYSIS_STATE_RUNNING", "ANALYSIS_STATE_CANCELLED"])
  })
})
