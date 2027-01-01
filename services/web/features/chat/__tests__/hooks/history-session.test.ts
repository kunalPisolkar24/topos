import { act, renderHook, waitFor } from "@testing-library/react"
import { InfiniteData } from "@tanstack/react-query"
import { beforeEach, describe, expect, it, vi } from "vitest"

import type { ChatMessage } from "@/features/chat/interfaces"
import { useChatHistory } from "@/features/chat/hooks/conversation/use-chat-history"
import { useChatSession } from "@/features/chat/hooks/conversation/use-chat-session"
import { useConversationMessages } from "@/features/chat/hooks/conversation/use-conversation-messages"
import type { ChatHistoryPage } from "@/features/chat/services/chats/interfaces"
import { createTestQueryClient, deferred, queryClientWrapper } from "@/__tests__/support/test-utils"

const mocks = vi.hoisted(() => ({
  getChatHistoryPage: vi.fn(),
  streamAnalysis: vi.fn(),
  replace: vi.fn(),
}))

vi.mock("@/features/chat/services/chats/get-chat-history", () => ({
  getChatHistoryPage: mocks.getChatHistoryPage,
}))

vi.mock("@/features/chat/services/analysis/stream-analysis", () => ({
  streamAnalysis: mocks.streamAnalysis,
}))

vi.mock("next/navigation", () => ({
  useRouter: () => ({ replace: mocks.replace, push: vi.fn(), back: vi.fn() }),
}))

function render<T>(hook: () => T, client = createTestQueryClient()) {
  return { client, ...renderHook(hook, { wrapper: queryClientWrapper(client) }) }
}

const msg = (id: string): ChatMessage => ({ id, role: "user", content: id })

beforeEach(() => {
  mocks.getChatHistoryPage.mockReset()
  mocks.streamAnalysis.mockReset()
  mocks.replace.mockClear()
})

describe("useChatHistory", () => {
  it("does not fetch without a chat id", () => {
    const { result } = render(() => useChatHistory(undefined))
    expect(result.current.messages).toEqual([])
    expect(mocks.getChatHistoryPage).not.toHaveBeenCalled()
  })

  it("flattens pages oldest-first and loadOlder fetches the next cursor once", async () => {
    const gate = deferred<ChatHistoryPage>()
    mocks.getChatHistoryPage
      .mockResolvedValueOnce({ messages: [msg("m3"), msg("m4")], nextCursor: "cur-1" })
      .mockReturnValueOnce(gate.promise)
      .mockResolvedValue({ messages: [], nextCursor: undefined })
    const { result } = render(() => useChatHistory("c1"))
    await waitFor(() => expect(result.current.messages.map((m) => m.id)).toEqual(["m3", "m4"]))
    expect(result.current.hasOlder).toBe(true)

    act(() => result.current.loadOlder())
    await waitFor(() => expect(mocks.getChatHistoryPage).toHaveBeenCalledTimes(2))
    await waitFor(() => expect(result.current.isLoadingOlder).toBe(true))
    act(() => result.current.loadOlder())
    expect(mocks.getChatHistoryPage).toHaveBeenCalledTimes(2)
    expect(mocks.getChatHistoryPage).toHaveBeenLastCalledWith(expect.anything(), "c1", "cur-1")

    await act(async () => gate.resolve({ messages: [msg("m1"), msg("m2")], nextCursor: undefined }))
    await waitFor(() =>
      expect(result.current.messages.map((m) => m.id)).toEqual(["m1", "m2", "m3", "m4"]),
    )
    expect(result.current.hasOlder).toBe(false)

    act(() => result.current.loadOlder())
    expect(mocks.getChatHistoryPage).toHaveBeenCalledTimes(2)
  })

  it("surfaces load errors", async () => {
    mocks.getChatHistoryPage.mockRejectedValue(new Error("down"))
    const { result } = render(() => useChatHistory("c1"))
    await waitFor(() => expect(result.current.loadError).not.toBeNull())
    expect(result.current.messages).toEqual([])
  })
})

describe("useConversationMessages", () => {
  it("talks to local state without a chat id", () => {
    const { result } = render(() => useConversationMessages(undefined))
    act(() => result.current.appendMessages([msg("1")]))
    expect(result.current.messages).toEqual([msg("1")])
    act(() => result.current.updateMessage("1", (m) => ({ ...m, content: "edited" })))
    expect(result.current.messages[0]?.content).toBe("edited")
    expect(mocks.getChatHistoryPage).not.toHaveBeenCalled()
  })

  it("talks to the history cache with a chat id", async () => {
    mocks.getChatHistoryPage.mockResolvedValue({ messages: [msg("1")], nextCursor: undefined })
    const { result, client } = render(() => useConversationMessages("c9"))
    await waitFor(() => expect(result.current.messages).toEqual([msg("1")]))

    act(() => result.current.appendMessages([msg("2")]))
    await waitFor(() => expect(result.current.messages.map((m) => m.id)).toEqual(["1", "2"]))

    act(() => result.current.updateMessage("2", (m) => ({ ...m, content: "cached" })))
    await waitFor(() => expect(result.current.messages[1]?.content).toBe("cached"))

    act(() => result.current.seedChat("c9", [msg("seed")]))
    await waitFor(() => expect(result.current.messages).toEqual([msg("seed")]))
    expect(client.getQueryData<InfiniteData<ChatHistoryPage>>(["chat", "c9"])?.pages[0]?.messages).toEqual([
      msg("seed"),
    ])
  })
})

describe("useChatSession (new chat)", () => {
  const finalResult = {
    model: "spark" as const,
    label: "Human" as const,
    confidence: 0.2,
    scores: { ai: 0.2, human: 0.8 },
    highlights: [],
  }

  function mockStream(gate?: ReturnType<typeof deferred<void>>) {
    mocks.streamAnalysis.mockImplementation(async function* (input: { userMessageId: string }) {
      yield { type: "accepted", chatId: "server-chat", userMessageId: input.userMessageId }
      yield { type: "started", totalChunks: 1, totalChars: 10 }
      if (gate) await gate.promise
      yield { type: "final", result: finalResult }
    })
  }

  it("starts empty, not pending, and full submit flow seeds + routes to the accepted chat", async () => {
    mockStream()
    const submissions: unknown[] = []
    mocks.streamAnalysis.mockImplementation(async function* (input: { userMessageId: string }) {
      submissions.push(input)
      yield { type: "accepted", chatId: "server-chat", userMessageId: input.userMessageId }
      yield { type: "started", totalChunks: 1, totalChars: 10 }
      yield { type: "final", result: finalResult }
    })
    const { result } = render(() => useChatSession())
    expect(result.current.messages).toEqual([])
    expect(result.current.isPending).toBe(false)
    expect(result.current.loadError).toBeNull()
    expect(result.current.chatId).toBeUndefined()

    act(() => result.current.submit({ text: "hello analysis", model: "spark" }))
    await waitFor(() => expect(mocks.replace).toHaveBeenCalledWith("/chat/server-chat"))
    expect(result.current.chatId).toBe("server-chat")
    expect(result.current.messages.map((m) => m.role)).toEqual(["user", "assistant"])
    expect(result.current.messages[1]).toMatchObject({ status: "completed" })
    expect(submissions[0]).toMatchObject({ text: "hello analysis", model: "spark", chatId: undefined })
  })

  it("cancelAnalysis aborts the stream and lands the assistant message as cancelled", async () => {
    const gate = deferred<void>()
    mocks.streamAnalysis.mockImplementation(async function* (input: { userMessageId: string }, signal: AbortSignal) {
      yield { type: "accepted", chatId: "server-chat", userMessageId: input.userMessageId }
      await new Promise<void>((_resolve, reject) => {
        gate.promise.then(() => {
          if (signal.aborted) reject(new DOMException("aborted", "AbortError"))
        })
        signal.addEventListener("abort", () => reject(new DOMException("aborted", "AbortError")), { once: true })
      })
    })
    const { result } = render(() => useChatSession())
    act(() => result.current.submit({ text: "hello analysis", model: "spark" }))
    await waitFor(() => expect(result.current.isAnalyzing).toBe(true))

    act(() => result.current.cancelAnalysis())
    await waitFor(() =>
      expect(result.current.messages.at(-1)?.status).toBe("cancelled"),
    )
    expect(result.current.isAnalyzing).toBe(false)
  })

  it("resets local messages and the accepted id when the prop chat id drops to undefined", async () => {
    mockStream()
    const { result, rerender } = renderHook(({ chatId }: { chatId?: string }) => useChatSession({ chatId }), {
      wrapper: queryClientWrapper(createTestQueryClient()),
      initialProps: { chatId: undefined as string | undefined },
    })
    act(() => result.current.submit({ text: "hello analysis", model: "spark" }))
    await waitFor(() => expect(result.current.chatId).toBe("server-chat"))

    rerender({ chatId: "server-chat" })
    expect(result.current.chatId).toBe("server-chat")
    rerender({ chatId: undefined })
    await waitFor(() => expect(result.current.messages).toEqual([]))
    expect(result.current.chatId).toBeUndefined()
  })
})

describe("useChatSession (existing chat)", () => {
  it("loads history, exposes pending/error from history only with a prop id, and retries failed messages", async () => {
    const failedAssistant: ChatMessage = {
      id: "a1",
      role: "assistant",
      content: "",
      sourceMessageId: "u1",
      status: "failed",
      progress: { model: "spark", processedChunks: 0, totalChunks: 0 },
    }
    mocks.getChatHistoryPage.mockResolvedValue({
      messages: [msg("u1"), failedAssistant],
      nextCursor: undefined,
    })
    mocks.streamAnalysis.mockImplementation(async function* () {
      yield { type: "started", totalChunks: 1, totalChars: 5 }
      yield {
        type: "final",
        result: {
          model: "spark",
          label: "AI",
          confidence: 0.9,
          scores: { ai: 0.9, human: 0.1 },
          highlights: [],
        },
      }
    })
    const { result } = render(() => useChatSession({ chatId: "c1" }))
    expect(result.current.isPending).toBe(true)
    await waitFor(() => expect(result.current.messages).toHaveLength(2))
    expect(result.current.isPending).toBe(false)
    expect(result.current.chatId).toBe("c1")

    act(() => result.current.retry("a1"))
    await waitFor(() => expect(result.current.messages[1]?.status).toBe("completed"))
    expect(mocks.replace).not.toHaveBeenCalled()
  })
})
