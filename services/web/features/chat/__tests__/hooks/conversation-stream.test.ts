import { act, renderHook, waitFor } from "@testing-library/react"
import { beforeEach, describe, expect, it, vi } from "vitest"

import type { ChatMessage } from "@/features/chat/interfaces"
import { useAnalysisStream } from "@/features/chat/hooks/conversation/use-analysis-stream"
import { useRetryMessage } from "@/features/chat/hooks/conversation/use-retry-message"
import { useRunAnalysis } from "@/features/chat/hooks/conversation/use-run-analysis"
import { useSubmitMessage } from "@/features/chat/hooks/conversation/use-submit-message"
import type { AnalysisStreamEvent, StreamAnalysisInput } from "@/features/chat/services/analysis/types"
import { createTestQueryClient, deferred, queryClientWrapper } from "@/__tests__/support/test-utils"

const mocks = vi.hoisted(() => ({
  streamAnalysis: vi.fn(),
  replace: vi.fn(),
}))

vi.mock("@/features/chat/services/analysis/stream-analysis", () => ({
  streamAnalysis: mocks.streamAnalysis,
}))

vi.mock("next/navigation", () => ({
  useRouter: () => ({ replace: mocks.replace, push: vi.fn(), back: vi.fn() }),
}))

const submission: StreamAnalysisInput = {
  text: "hello",
  model: "spark",
  chatId: "c1",
  userMessageId: "u1",
  assistantMessageId: "a1",
}

beforeEach(() => {
  mocks.streamAnalysis.mockReset()
  mocks.replace.mockClear()
})

describe("useAnalysisStream", () => {
  it("streams events, tracks running state, and guards concurrent runs", async () => {
    const gate = deferred<void>()
    const signals: AbortSignal[] = []
    mocks.streamAnalysis.mockImplementation(async function* (_input: StreamAnalysisInput, signal: AbortSignal) {
      signals.push(signal)
      yield { type: "started", totalChunks: 1, totalChars: 5 } as AnalysisStreamEvent
      await gate.promise
      yield { type: "progress", processedChunks: 1, totalChunks: 1 } as AnalysisStreamEvent
    })
    const { result } = renderHook(() => useAnalysisStream())
    const events: AnalysisStreamEvent[] = []
    let runPromise: Promise<boolean> | undefined
    act(() => {
      runPromise = result.current.run(submission, (e) => events.push(e))
    })
    await waitFor(() => expect(events).toHaveLength(1))
    expect(result.current.isRunning).toBe(true)

    await expect(result.current.run(submission, () => {})).resolves.toBe(false)
    expect(mocks.streamAnalysis).toHaveBeenCalledTimes(1)
    expect(signals[0]).toBeInstanceOf(AbortSignal)

    await act(async () => {
      gate.resolve()
      await runPromise
    })
    expect(events.map((e) => e.type)).toEqual(["started", "progress"])
    expect(result.current.isRunning).toBe(false)
  })

  it("cancel() aborts the in-flight controller and unmount aborts too", async () => {
    const signals: AbortSignal[] = []
    const gates: Array<ReturnType<typeof deferred<void>>> = []
    mocks.streamAnalysis.mockImplementation(async function* (_input: StreamAnalysisInput, signal: AbortSignal) {
      signals.push(signal)
      const gate = deferred<void>()
      gates.push(gate)
      await gate.promise
    })
    const { result, unmount } = renderHook(() => useAnalysisStream())
    let runPromise: Promise<boolean> | undefined
    act(() => {
      runPromise = result.current.run(submission, () => {})
    })
    await waitFor(() => expect(signals).toHaveLength(1))
    act(() => result.current.cancel())
    expect(signals[0]?.aborted).toBe(true)
    await act(async () => {
      gates[0]?.resolve()
      await runPromise
    })

    let secondRun: Promise<boolean> | undefined
    act(() => {
      secondRun = result.current.run(submission, () => {})
    })
    await waitFor(() => expect(signals).toHaveLength(2))
    unmount()
    expect(signals[1]?.aborted).toBe(true)
    await act(async () => {
      gates[1]?.resolve()
      await secondRun
    })
  })

  it("propagates stream failures and frees the slot for a retry", async () => {
    mocks.streamAnalysis
      .mockImplementationOnce(async function* () {
        throw new Error("stream down")
      })
      .mockImplementationOnce(async function* () {
        yield { type: "accepted", chatId: "c1", userMessageId: "u1" } as AnalysisStreamEvent
      })
    const { result } = renderHook(() => useAnalysisStream())
    await expect(result.current.run(submission, () => {})).rejects.toThrow("stream down")
    expect(result.current.isRunning).toBe(false)
    await expect(result.current.run(submission, () => {})).resolves.toBe(true)
  })
})

describe("useRunAnalysis", () => {
  function setup(runImpl: (input: StreamAnalysisInput, onEvent: (e: AnalysisStreamEvent) => void) => Promise<boolean>) {
    const client = createTestQueryClient()
    const invalidate = vi.spyOn(client, "invalidateQueries")
    const updateMessage = vi.fn()
    const acceptChatId = vi.fn()
    const onAccepted = vi.fn()
    const rendered = renderHook(
      () => useRunAnalysis({ run: runImpl, updateMessage, acceptChatId }),
      { wrapper: queryClientWrapper(client) },
    )
    return { client, invalidate, updateMessage, acceptChatId, onAccepted, ...rendered }
  }

  const applyTo = (updateMessage: ReturnType<typeof vi.fn>, sample: ChatMessage) =>
    // updateMessage receives updaters; apply them to the sample in call order.
    updateMessage.mock.calls.map((call) => (call[1] as (m: ChatMessage) => ChatMessage)(sample))

  const sample: ChatMessage = {
    id: "a1",
    role: "assistant",
    content: "",
    sourceMessageId: "u1",
    status: "running",
    progress: { model: "spark", processedChunks: 0, totalChunks: 0 },
  }

  it("accepted (same user id): accepts the chat, invalidates the chat list, fires onAccepted", async () => {
    const run = async (_input: StreamAnalysisInput, onEvent: (e: AnalysisStreamEvent) => void) => {
      onEvent({ type: "accepted", chatId: "c9", userMessageId: "u1" })
      return true
    }
    const { result, invalidate, acceptChatId, updateMessage, onAccepted } = setup(run)
    await act(async () => result.current.runFor("a1", submission, onAccepted))
    expect(acceptChatId).toHaveBeenCalledWith("c9")
    expect(invalidate).toHaveBeenCalledWith({ queryKey: ["chat-list"] })
    expect(onAccepted).toHaveBeenCalledWith("c9")
    expect(updateMessage).not.toHaveBeenCalled()
  })

  it("accepted (server-remapped user id): rewrites the assistant source and the user message id", async () => {
    const run = async (_input: StreamAnalysisInput, onEvent: (e: AnalysisStreamEvent) => void) => {
      onEvent({ type: "accepted", chatId: "c9", userMessageId: "srv-u1" })
      return true
    }
    const { result, updateMessage } = setup(run)
    await act(async () => result.current.runFor("a1", submission))
    expect(updateMessage).toHaveBeenCalledTimes(2)
    const first = updateMessage.mock.calls[0] as [string, (m: ChatMessage) => ChatMessage]
    const second = updateMessage.mock.calls[1] as [string, (m: ChatMessage) => ChatMessage]
    expect(first[0]).toBe("a1")
    expect(first[1](sample).sourceMessageId).toBe("srv-u1")
    expect(second[0]).toBe("u1")
    expect(second[1](sample).id).toBe("srv-u1")
  })

  it("started/progress/final events apply to the assistant message and invalidate usage at the end", async () => {
    const finalResult = {
      model: "spark" as const,
      label: "AI" as const,
      confidence: 0.9,
      scores: { ai: 0.9, human: 0.1 },
      highlights: [],
    }
    const run = async (_input: StreamAnalysisInput, onEvent: (e: AnalysisStreamEvent) => void) => {
      onEvent({ type: "started", totalChunks: 2, totalChars: 100 })
      onEvent({ type: "final", result: finalResult })
      return true
    }
    const { result, invalidate, updateMessage } = setup(run)
    await act(async () => result.current.runFor("a1", submission))
    expect(invalidate).toHaveBeenCalledWith({ queryKey: ["usage"] })
    const applied = applyTo(updateMessage, sample)
    expect(applied[0]).toMatchObject({ status: "running", progress: { totalChunks: 2 } })
    expect(applied[1]).toMatchObject({ status: "completed", analysis: finalResult })
  })

  it("error events invalidate usage and fail the message via applyAnalysisEvent", async () => {
    const run = async (_input: StreamAnalysisInput, onEvent: (e: AnalysisStreamEvent) => void) => {
      onEvent({ type: "error", message: "boom", kind: "rate_limited" })
      return true
    }
    const { result, invalidate, updateMessage } = setup(run)
    await act(async () => result.current.runFor("a1", submission))
    expect(invalidate).toHaveBeenCalledWith({ queryKey: ["usage"] })
    expect(applyTo(updateMessage, sample)[0]).toMatchObject({ status: "failed", error: "boom" })
  })

  it("abort failures cancel the message; other failures fail it with their message", async () => {
    const abortRun = async () => {
      throw new DOMException("aborted", "AbortError")
    }
    const aborted = setup(abortRun)
    await act(async () => aborted.result.current.runFor("a1", submission))
    expect(applyTo(aborted.updateMessage, sample)[0]).toMatchObject({ status: "cancelled", error: undefined })

    const failRun = async () => {
      throw new Error("network down")
    }
    const failed = setup(failRun)
    await act(async () => failed.result.current.runFor("a1", submission))
    expect(applyTo(failed.updateMessage, sample)[0]).toMatchObject({ status: "failed", error: "network down" })

    const weirdRun = async () => {
      throw "string failure"
    }
    const weird = setup(weirdRun)
    await act(async () => weird.result.current.runFor("a1", submission))
    expect(applyTo(weird.updateMessage, sample)[0]).toMatchObject({
      status: "failed",
      error: "Analysis failed. Please try again.",
    })
  })
})

describe("useSubmitMessage", () => {
  function setup(overrides: {
    isRunning?: boolean
    effectiveChatId?: string
    runForImpl?: (assistantId: string, input: StreamAnalysisInput) => Promise<void>
  } = {}) {
    const appendMessages = vi.fn()
    const seedChat = vi.fn()
    const runFor = vi.fn(async (assistantId: string, input: StreamAnalysisInput) => {
      await overrides.runForImpl?.(assistantId, input)
    })
    const acceptedChatIdRef = { current: undefined as string | undefined }
    const optimistic: ChatMessage[] = []
    const localMessagesRef = { current: optimistic }
    const rendered = renderHook(() =>
      useSubmitMessage({
        isRunning: overrides.isRunning ?? false,
        effectiveChatId: overrides.effectiveChatId,
        acceptedChatIdRef,
        localMessagesRef,
        appendMessages: (msgs) => {
          optimistic.push(...msgs)
          appendMessages(msgs)
        },
        seedChat,
        runFor,
      }),
    )
    return { appendMessages, seedChat, runFor, acceptedChatIdRef, localMessagesRef, optimistic, ...rendered }
  }

  it("appends user + running assistant optimistically and runs analysis for an existing chat", async () => {
    const { result, appendMessages, runFor, seedChat } = setup({ effectiveChatId: "c1" })
    act(() => result.current.submit({ text: "hello", model: "flare" }))
    expect(appendMessages).toHaveBeenCalledTimes(1)
    const appended = appendMessages.mock.calls[0]?.[0] as ChatMessage[]
    expect(appended[0]).toMatchObject({ role: "user", content: "hello" })
    expect(appended[1]).toMatchObject({ role: "assistant", status: "running", sourceMessageId: appended[0]?.id })

    await waitFor(() => expect(runFor).toHaveBeenCalled())
    expect(runFor).toHaveBeenCalledWith(
      appended[1]?.id,
      expect.objectContaining({ text: "hello", model: "flare", chatId: "c1", userMessageId: appended[0]?.id }),
    )
    expect(seedChat).not.toHaveBeenCalled()
    expect(mocks.replace).not.toHaveBeenCalled()
  })

  it("seeds the cache and routes to the new chat after a new-chat submission accepts an id", async () => {
    const ctx = setup({
      runForImpl: async () => {
        ctx.acceptedChatIdRef.current = "new-chat"
      },
    })
    act(() => ctx.result.current.submit({ text: "hello", model: "spark" }))
    await waitFor(() => expect(mocks.replace).toHaveBeenCalledWith("/chat/new-chat"))
    expect(ctx.seedChat).toHaveBeenCalledWith("new-chat", ctx.optimistic)
    expect(ctx.optimistic).toHaveLength(2)
  })

  it("does not seed or route when the new chat never accepts an id", async () => {
    const { result, runFor, seedChat } = setup()
    act(() => result.current.submit({ text: "hello", model: "spark" }))
    await waitFor(() => expect(runFor).toHaveBeenCalled())
    await act(async () => undefined)
    expect(seedChat).not.toHaveBeenCalled()
    expect(mocks.replace).not.toHaveBeenCalled()
  })

  it("no-ops while an analysis is running", () => {
    const { result, appendMessages } = setup({ isRunning: true })
    act(() => result.current.submit({ text: "hello", model: "spark" }))
    expect(appendMessages).not.toHaveBeenCalled()
  })
})

describe("useRetryMessage", () => {
  const source: ChatMessage = { id: "u1", role: "user", content: "orig" }
  const failed: ChatMessage = {
    id: "a1",
    role: "assistant",
    content: "",
    sourceMessageId: "u1",
    status: "failed",
    progress: { model: "flare", processedChunks: 1, totalChunks: 2 },
  }

  function setup(overrides: { isRunning?: boolean; messages?: readonly ChatMessage[] } = {}) {
    const updateMessage = vi.fn()
    const runFor = vi.fn(async () => undefined)
    const rendered = renderHook(() =>
      useRetryMessage({
        isRunning: overrides.isRunning ?? false,
        messages: overrides.messages ? [...overrides.messages] : [source, failed],
        effectiveChatId: "c1",
        updateMessage,
        runFor,
      }),
    )
    return { updateMessage, runFor, ...rendered }
  }

  it("resets the assistant to a fresh running message and replays the source text", async () => {
    const { result, updateMessage, runFor } = setup()
    act(() => result.current.retry("a1"))
    expect(updateMessage).toHaveBeenCalledTimes(1)
    const updater = updateMessage.mock.calls[0]?.[1] as (m: ChatMessage) => ChatMessage
    expect(updater(failed)).toMatchObject({
      id: "a1",
      status: "running",
      sourceMessageId: "u1",
      progress: { model: "flare", processedChunks: 0, totalChunks: 0 },
    })
    await waitFor(() => expect(runFor).toHaveBeenCalled())
    expect(runFor).toHaveBeenCalledWith("a1", {
      text: "orig",
      model: "flare",
      chatId: "c1",
      userMessageId: "u1",
      assistantMessageId: "a1",
    })
  })

  it.each([
    [{ isRunning: true }, "a1"],
    [{}, "a2"],
    [{ messages: [source] }, "u1"],
  ] as const)("no-ops for %#", (overrides, id) => {
    const { result, updateMessage, runFor } = setup(overrides)
    act(() => result.current.retry(id))
    expect(updateMessage).not.toHaveBeenCalled()
    expect(runFor).not.toHaveBeenCalled()
  })
})
