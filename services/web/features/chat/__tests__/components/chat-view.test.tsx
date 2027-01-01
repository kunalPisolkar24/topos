import { fireEvent, render, screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { beforeEach, describe, expect, it, vi } from "vitest"

import { createTestQueryClient, queryClientWrapper } from "@/__tests__/support/test-utils"

const h = vi.hoisted(() => ({
  premium: false,
  session: {
    messages: [] as unknown[],
    isPending: false,
    loadError: null as Error | null,
    hasOlder: false,
    isLoadingOlder: false,
    loadOlder: vi.fn(),
    isAnalyzing: false,
    submit: vi.fn(),
    cancelAnalysis: vi.fn(),
    retry: vi.fn(),
    chatId: undefined,
  } as unknown as UseChatSessionReturn,
}))

vi.mock("@/features/chat/hooks/conversation/use-chat-session", () => ({
  useChatSession: () => h.session,
}))

vi.mock("@/features/settings/hooks/use-usage", () => ({
  useUsage: () => ({
    usage: { premium: h.premium },
    isPending: false,
    error: null,
    refetch: vi.fn(),
  }),
}))

vi.mock("@/features/chat/services/analysis/extract-document", () => ({
  extractDocument: vi.fn(),
}))

vi.mock("framer-motion")

vi.mock("@/components/ui/message-scroller", async () => {
  const React = await import("react")
  const make = (slot: string) => {
    function ScrollerPart(props: Record<string, unknown>) {
      const { children, ...rawRest } = props as Record<string, unknown>
      const rest: Record<string, unknown> = {}
      for (const [k, v] of Object.entries(rawRest)) {
        if (!["messageId", "scrollAnchor", "direction", "render"].includes(k)) rest[k] = v
      }
      return React.createElement(
        "div",
        { "data-slot": slot, ...rest },
        children as React.ReactNode,
      )
    }
    ScrollerPart.displayName = `ScrollerPart(${slot})`
    return ScrollerPart
  }
  return {
    MessageScrollerProvider: make("provider"),
    MessageScroller: make("root"),
    MessageScrollerViewport: make("viewport"),
    MessageScrollerContent: make("content"),
    MessageScrollerItem: make("item"),
    MessageScrollerButton: (props: Record<string, unknown>) =>
      React.createElement(
        "button",
        { "data-slot": "scroll-button", onClick: props.onClick as (() => void) | undefined },
        props.children as React.ReactNode,
      ),
    useMessageScroller: vi.fn(),
    useMessageScrollerScrollable: vi.fn(),
    useMessageScrollerVisibility: vi.fn(),
  }
})

import { TooltipProvider } from "@/components/ui/tooltip"
import { ChatLoadErrorState } from "@/features/chat/components/chat-view/chat-load-error-state"
import { ChatLoadingState } from "@/features/chat/components/chat-view/chat-loading-state"
import { ChatView } from "@/features/chat/components/chat-view/chat-view"
import { chatLoadErrorMessage } from "@/features/chat/components/chat-view/errors"
import { MessageList } from "@/features/chat/components/message-list/message-list"
import { MIN_TEXT_LENGTH } from "@/features/chat/constants"
import type { ChatMessage } from "@/features/chat/interfaces"
import type { UseChatSessionReturn } from "@/features/chat/hooks/conversation/interfaces"

const userMessage: ChatMessage = { id: "u1", role: "user", content: "please check this text" }
const failedMessage: ChatMessage = {
  id: "a1",
  role: "assistant",
  content: "",
  status: "failed",
  error: "analysis blew up",
  sourceMessageId: "u1",
}

function renderView(ui: React.ReactNode) {
  const qc = queryClientWrapper(createTestQueryClient())
  return render(<TooltipProvider>{ui}</TooltipProvider>, {
    wrapper: ({ children }) => qc({ children }),
  })
}

function setSession(over: Partial<UseChatSessionReturn>) {
  h.session = {
    messages: [],
    isPending: false,
    loadError: null,
    hasOlder: false,
    isLoadingOlder: false,
    loadOlder: vi.fn(),
    isAnalyzing: false,
    submit: vi.fn(),
    cancelAnalysis: vi.fn(),
    retry: vi.fn(),
    chatId: undefined,
    ...over,
  } as UseChatSessionReturn
}

beforeEach(() => {
  h.premium = false
  setSession({})
})

describe("ChatView states via session hook", () => {
  it("chatId pending shows loading state (input still mounted)", () => {
    setSession({ isPending: true, messages: [] })
    renderView(<ChatView chatId="chat-1" />)
    expect(screen.getByRole("status")).toHaveTextContent("Loading conversation…")
    expect(screen.getByLabelText("Text to analyze")).toBeInTheDocument()
  })

  it("chatId load error shows mapped message and new-chat link", () => {
    const error = new Error("network down")
    setSession({ loadError: error })
    renderView(<ChatView chatId="chat-1" />)
    expect(screen.getByRole("alert")).toHaveTextContent(chatLoadErrorMessage(error))
    expect(screen.getByRole("link", { name: "Start a new chat" })).toHaveAttribute("href", "/chat")
  })

  it("no chatId and no messages shows empty state", () => {
    setSession({ messages: [] })
    renderView(<ChatView />)
    expect(screen.getByText("Chunk-level highlights")).toBeInTheDocument()
    expect(screen.queryByText("Loading conversation…")).toBeNull()
  })

  it("pending without chatId does not show loading state (falls to empty)", () => {
    setSession({ isPending: true, messages: [] })
    renderView(<ChatView />)
    expect(screen.queryByText("Loading conversation…")).toBeNull()
  })

  it("messages render list; failed retry calls session retry with the message id", async () => {
    setSession({ messages: [userMessage, failedMessage] })
    renderView(<ChatView chatId="chat-1" />)
    expect(screen.getByText("please check this text")).toBeInTheDocument()
    expect(screen.getByText("analysis blew up")).toBeInTheDocument()
    await userEvent.click(screen.getByRole("button", { name: /Retry/ }))
    expect(h.session.retry).toHaveBeenCalledWith("a1")
  })

  it("analyzing disables retry and swaps input submit for cancel wired to session", async () => {
    setSession({ messages: [userMessage, failedMessage], isAnalyzing: true })
    renderView(<ChatView chatId="chat-1" />)
    expect(screen.getByRole("button", { name: /Retry/ })).toBeDisabled()
    await userEvent.click(screen.getByRole("button", { name: "Stop analysis" }))
    expect(h.session.cancelAnalysis).toHaveBeenCalledTimes(1)
  })

  it("submitting through the mounted input calls session submit", async () => {
    setSession({ messages: [userMessage] })
    renderView(<ChatView chatId="chat-1" />)
    const textarea = screen.getByLabelText("Text to analyze")
    const text = "b".repeat(MIN_TEXT_LENGTH)
    fireEvent.change(textarea, { target: { value: text } })
    await userEvent.click(screen.getByRole("button", { name: "Send message" }))
    await waitFor(() =>
      expect(h.session.submit).toHaveBeenCalledWith({ text, model: "spark" }),
    )
  })
})

describe("ChatLoading/Error states direct", () => {
  it("render their copy", () => {
    render(<ChatLoadingState />)
    expect(screen.getByRole("status")).toHaveTextContent("Loading conversation…")
    render(<ChatLoadErrorState message="custom load failure" />)
    expect(screen.getByRole("alert")).toHaveTextContent("custom load failure")
  })
})

describe("MessageList direct", () => {
  it("renders messages, loading-older row, and only wires retry for failed/cancelled", async () => {
    const onRetry = vi.fn()
    const completed: ChatMessage = {
      id: "a2",
      role: "assistant",
      content: "",
      status: "completed",
      analysis: {
        model: "spark",
        label: "Human",
        confidence: 0.8,
        scores: { human: 0.8, ai: 0.2 },
        highlights: [],
      },
    }
    renderView(
      <MessageList
        messages={[userMessage, completed, failedMessage]}
        onRetry={onRetry}
        isLoadingOlder
      />,
    )
    expect(screen.getByText("please check this text")).toBeInTheDocument()
    expect(screen.getByText("Loading older messages…")).toBeInTheDocument()
    await userEvent.click(screen.getByRole("button", { name: /Retry/ }))
    expect(onRetry).toHaveBeenCalledWith("a1")
  })

  it("failed message without onRetry shows no retry button", () => {
    renderView(<MessageList messages={[failedMessage]} />)
    expect(screen.queryByRole("button", { name: /Retry/ })).toBeNull()
  })

  it("cancelled message retry is wired too", async () => {
    const onRetry = vi.fn()
    renderView(
      <MessageList
        messages={[{ ...failedMessage, id: "a9", status: "cancelled" }]}
        onRetry={onRetry}
      />,
    )
    await userEvent.click(screen.getByRole("button", { name: /Retry/ }))
    expect(onRetry).toHaveBeenCalledWith("a9")
  })
})
