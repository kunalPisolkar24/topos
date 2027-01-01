import { act, renderHook } from "@testing-library/react"
import { InfiniteData } from "@tanstack/react-query"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"

import type { ChatMessage } from "@/features/chat/interfaces"
import { useAcceptedChatId } from "@/features/chat/hooks/conversation/use-accepted-chat-id"
import { useAnalysisHighlightPanel } from "@/features/chat/hooks/conversation/use-analysis-highlight-panel"
import { useChatHistoryCache } from "@/features/chat/hooks/conversation/use-chat-history-cache"
import { useLocalMessages } from "@/features/chat/hooks/conversation/use-local-messages"
import { useMessageList } from "@/features/chat/hooks/conversation/use-message-list"
import { useLoadOlderSentinel } from "@/features/chat/hooks/use-load-older-sentinel"
import { createTestQueryClient, queryClientWrapper } from "@/__tests__/support/test-utils"

const message = (id: string, content = id): ChatMessage => ({ id, role: "user", content })

class FakeIntersectionObserver {
  static instances: FakeIntersectionObserver[] = []
  callback: IntersectionObserverCallback
  options?: IntersectionObserverInit
  observed: Element[] = []
  disconnected = false
  constructor(callback: IntersectionObserverCallback, options?: IntersectionObserverInit) {
    this.callback = callback
    this.options = options
    FakeIntersectionObserver.instances.push(this)
  }
  observe(el: Element) {
    this.observed.push(el)
  }
  unobserve() {}
  disconnect() {
    this.disconnected = true
  }
  takeRecords() {
    return []
  }
  trigger(isIntersecting: boolean) {
    this.callback(
      [{ isIntersecting, target: this.observed[0] } as IntersectionObserverEntry],
      this as unknown as IntersectionObserver,
    )
  }
}

beforeEach(() => {
  FakeIntersectionObserver.instances = []
  vi.stubGlobal("IntersectionObserver", FakeIntersectionObserver)
})

afterEach(() => vi.unstubAllGlobals())

describe("useAcceptedChatId", () => {
  it("prop chat id wins over accepted id, and reset clears both ref and state", () => {
    const { result, rerender } = renderHook(({ chatId }) => useAcceptedChatId(chatId), {
      initialProps: { chatId: undefined as string | undefined },
    })
    expect(result.current.effectiveChatId).toBeUndefined()

    act(() => result.current.accept("chat-1"))
    expect(result.current.acceptedChatId).toBe("chat-1")
    expect(result.current.acceptedChatIdRef.current).toBe("chat-1")
    expect(result.current.effectiveChatId).toBe("chat-1")

    rerender({ chatId: "prop-chat" })
    expect(result.current.effectiveChatId).toBe("prop-chat")

    act(() => result.current.reset())
    expect(result.current.acceptedChatId).toBeUndefined()
    expect(result.current.acceptedChatIdRef.current).toBeUndefined()
    expect(result.current.effectiveChatId).toBe("prop-chat")
  })
})

describe("useLocalMessages", () => {
  it("appends, updates by id (keeping the ref in sync), and resets", () => {
    const { result } = renderHook(() => useLocalMessages())
    expect(result.current.messages).toEqual([])

    act(() => result.current.appendMessages([message("1", "one")]))
    act(() => result.current.appendMessages([message("2", "two")]))
    expect(result.current.messages.map((m) => m.id)).toEqual(["1", "2"])
    expect(result.current.messagesRef.current).toEqual(result.current.messages)

    act(() =>
      result.current.updateMessage("1", (m) => ({ ...m, content: "edited" })),
    )
    expect(result.current.messages[0]?.content).toBe("edited")
    expect(result.current.messagesRef.current[0]?.content).toBe("edited")

    act(() => result.current.updateMessage("missing", (m) => ({ ...m, content: "nope" })))
    expect(result.current.messages).toHaveLength(2)

    act(() => result.current.reset())
    expect(result.current.messages).toEqual([])
    expect(result.current.messagesRef.current).toEqual([])
  })
})

describe("useChatHistoryCache", () => {
  function setup() {
    const client = createTestQueryClient()
    const rendered = renderHook(() => useChatHistoryCache(), {
      wrapper: queryClientWrapper(client),
    })
    return { client, ...rendered }
  }

  it("seeds and appends pages, creating the entry when absent", () => {
    const { client, result } = setup()
    act(() => result.current.seedChat("c1", [message("1")]))
    expect(client.getQueryData<InfiniteData<{ messages: ChatMessage[] }>>(["chat", "c1"])).toEqual({
      pages: [{ messages: [message("1")] }],
      pageParams: [undefined],
    })

    act(() => result.current.appendMessages("c1", [message("2")]))
    const data = client.getQueryData<InfiniteData<{ messages: ChatMessage[] }>>(["chat", "c1"])
    expect(data?.pages[0]?.messages.map((m) => m.id)).toEqual(["1", "2"])

    act(() => result.current.appendMessages("fresh", [message("9")]))
    expect(
      client.getQueryData<InfiniteData<{ messages: ChatMessage[] }>>(["chat", "fresh"]),
    ).toEqual({ pages: [{ messages: [message("9")] }], pageParams: [undefined] })
  })

  it("updates a message across all pages and no-ops without cached data", () => {
    const { client, result } = setup()
    act(() => result.current.updateMessage("nope", "missing", (m) => ({ ...m, content: "x" })))
    expect(client.getQueryData(["chat", "nope"])).toBeUndefined()

    client.setQueryData<InfiniteData<{ messages: ChatMessage[] }>>(["chat", "c1"], {
      pages: [{ messages: [message("1")] }, { messages: [message("2")] }],
      pageParams: [undefined, "cur"],
    })
    act(() =>
      result.current.updateMessage("c1", "2", (m) => ({ ...m, content: "updated" })),
    )
    const data = client.getQueryData<InfiniteData<{ messages: ChatMessage[] }>>(["chat", "c1"])
    expect(data?.pages[1]?.messages[0]?.content).toBe("updated")
    expect(data?.pages[0]?.messages[0]?.content).toBe("1")
    expect(data?.pageParams).toEqual([undefined, "cur"])
  })
})

describe("useAnalysisHighlightPanel", () => {
  const highlighted = { charStart: 0, charEnd: 5, aiConfidence: 0.9, label: "AI" as const }

  it("starts expanded for short text and collapsed for long text, toggling either way", () => {
    const short = renderHook(() =>
      useAnalysisHighlightPanel({ sourceText: "hello world", highlights: [highlighted] }),
    )
    expect(short.result.current.canCollapse).toBe(false)
    expect(short.result.current.isExpanded).toBe(true)
    expect(short.result.current.isCollapsed).toBe(false)
    act(() => short.result.current.toggleExpanded())
    expect(short.result.current.isExpanded).toBe(false)
    expect(short.result.current.isCollapsed).toBe(false)

    const long = "word ".repeat(200)
    const grown = renderHook(() =>
      useAnalysisHighlightPanel({ sourceText: long, highlights: [highlighted] }),
    )
    expect(grown.result.current.canCollapse).toBe(true)
    expect(grown.result.current.isExpanded).toBe(false)
    expect(grown.result.current.isCollapsed).toBe(true)
    act(() => grown.result.current.toggleExpanded())
    expect(grown.result.current.isCollapsed).toBe(false)
  })

  it("reports emptiness for empty source, no highlights, and builds segments otherwise", () => {
    const empty = renderHook(() =>
      useAnalysisHighlightPanel({ sourceText: "", highlights: [highlighted] }),
    )
    expect(empty.result.current.isEmpty).toBe(true)
    expect(empty.result.current.segments).toEqual([])

    const noHighlights = renderHook(() =>
      useAnalysisHighlightPanel({ sourceText: "hello", highlights: [] }),
    )
    expect(noHighlights.result.current.isEmpty).toBe(true)

    const normal = renderHook(() =>
      useAnalysisHighlightPanel({ sourceText: "hello world", highlights: [highlighted] }),
    )
    expect(normal.result.current.isEmpty).toBe(false)
    expect(normal.result.current.segments[0]).toMatchObject({ tone: "AI" })
  })
})

describe("useLoadOlderSentinel", () => {
  it("observes only when enabled with a handler and an element, fires on intersection, cleans up", () => {
    const onLoadOlder = vi.fn()
    const { result, rerender, unmount } = renderHook(
      ({ enabled }: { enabled: boolean }) => useLoadOlderSentinel({ enabled, onLoadOlder }),
      { initialProps: { enabled: false } },
    )
    // Disabled: no observer even once an element exists.
    const element = document.createElement("div")
    result.current.current = element
    rerender({ enabled: false })
    expect(FakeIntersectionObserver.instances).toHaveLength(0)

    rerender({ enabled: true })
    expect(FakeIntersectionObserver.instances).toHaveLength(1)
    const observer = FakeIntersectionObserver.instances[0] as FakeIntersectionObserver
    expect(observer.observed).toEqual([element])
    expect(observer.options).toEqual({ rootMargin: "240px" })

    act(() => observer.trigger(false))
    expect(onLoadOlder).not.toHaveBeenCalled()
    act(() => observer.trigger(true))
    expect(onLoadOlder).toHaveBeenCalledTimes(1)

    rerender({ enabled: false })
    expect(observer.disconnected).toBe(true)

    unmount()
  })

  it("never observes without a load-older handler", () => {
    const { result, rerender } = renderHook(() => useLoadOlderSentinel({ enabled: true }), {
      initialProps: undefined,
    })
    result.current.current = document.createElement("div")
    rerender()
    expect(FakeIntersectionObserver.instances).toHaveLength(0)
  })
})

describe("useMessageList", () => {
  it("resolves source text by id and builds retry handlers only for failed/cancelled messages", () => {
    const onRetry = vi.fn()
    const messages: ChatMessage[] = [
      { id: "u1", role: "user", content: "source text" },
      { id: "a1", role: "assistant", content: "", status: "failed", sourceMessageId: "u1" },
      { id: "a2", role: "assistant", content: "", status: "completed", sourceMessageId: "u1" },
      { id: "a3", role: "assistant", content: "", status: "cancelled", sourceMessageId: "u1" },
    ]
    const { result } = renderHook(() => useMessageList({ messages, onRetry }))
    expect(result.current.sourceTextFor("u1")).toBe("source text")
    expect(result.current.sourceTextFor("missing")).toBeUndefined()
    expect(result.current.sourceTextFor(undefined)).toBeUndefined()
    expect(result.current.sentinelRef.current).toBeNull()

    const failedHandler = result.current.retryHandlerFor(messages[1] as ChatMessage)
    expect(failedHandler).toBeTypeOf("function")
    act(() => failedHandler?.())
    expect(onRetry).toHaveBeenCalledWith("a1")

    expect(result.current.retryHandlerFor(messages[2] as ChatMessage)).toBeUndefined()
    expect(result.current.retryHandlerFor(messages[3] as ChatMessage)).toBeTypeOf("function")
  })

  it("no retry handler without an onRetry callback", () => {
    const { result } = renderHook(() =>
      useMessageList({ messages: [{ id: "a1", role: "assistant", content: "", status: "failed" }] }),
    )
    expect(result.current.retryHandlerFor({ id: "a1", role: "assistant", content: "", status: "failed" })).toBeUndefined()
  })
})
