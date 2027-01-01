import { createRef } from "react"
import { render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { beforeEach, describe, expect, it, vi } from "vitest"
import { framerMockState } from "framer-motion"

import { TooltipProvider } from "@/components/ui/tooltip"
import type { ChatSummary } from "@/lib/users/types"

const h = vi.hoisted(() => ({
  sheetProps: null as Record<string, unknown> | null,
  footerProps: null as Record<string, unknown> | null,
  history: {
    chats: [] as ChatSummary[],
    isPending: false,
    loadError: null as Error | null,
    isLoadingOlder: false,
    isLoadingOlderError: false,
    loadOlder: vi.fn(),
    refetchChats: vi.fn(),
    isRefetchingChats: false,
    activeChatId: null as string | null,
    sentinelRef: { current: null },
  },
  sidebar: {
    isOpen: true,
    collapsed: false,
    toggle: vi.fn(),
    chatActions: null as never,
    openNewChat: vi.fn(),
  },
  mobileSidebar: {
    open: false,
    setOpen: vi.fn(),
    close: vi.fn(),
    chatActions: null as never,
    openNewChat: vi.fn(),
    handleRenameRequest: vi.fn(),
  },
}))

vi.mock("framer-motion")

vi.mock("@/features/chat/hooks/layout/sidebar/use-sidebar-history", () => ({
  useSidebarHistory: () => h.history,
}))

vi.mock("@/features/chat/hooks/layout/sidebar/use-sidebar", () => ({
  useSidebar: () => h.sidebar,
}))

vi.mock("@/features/chat/hooks/layout/sidebar/use-mobile-sidebar", () => ({
  useMobileSidebar: () => h.mobileSidebar,
}))

vi.mock("@/components/ui/dropdown-menu", async () => {
  const React = await import("react")
  return {
    DropdownMenu: ({ children }: { children: React.ReactNode }) =>
      React.createElement(React.Fragment, null, children),
    DropdownMenuTrigger: ({ children }: { children: React.ReactNode }) =>
      React.createElement(React.Fragment, null, children),
    DropdownMenuContent: ({ children }: { children: React.ReactNode }) =>
      React.createElement("div", null, children),
    DropdownMenuItem: (props: Record<string, unknown>) =>
      React.createElement(
        "button",
        {
          type: "button",
          disabled: props.disabled as boolean | undefined,
          onClick: () => (props.onSelect as (() => void) | undefined)?.(),
        },
        props.children as React.ReactNode,
      ),
  }
})

vi.mock("@/components/ui/sheet", async () => {
  const React = await import("react")
  return {
    Sheet: (props: Record<string, unknown>) => {
      h.sheetProps = props
      return React.createElement(React.Fragment, null, props.children as React.ReactNode)
    },
    SheetTrigger: ({ children }: { children: React.ReactNode }) =>
      React.createElement(React.Fragment, null, children),
    SheetContent: (props: Record<string, unknown>) =>
      React.createElement("div", null, props.children as React.ReactNode),
    SheetTitle: ({ children, className }: { children: React.ReactNode; className?: string }) =>
      React.createElement("h2", { className }, children),
  }
})

vi.mock("@/features/chat/components/layout/user-menu", async () => {
  const React = await import("react")
  return {
    UserMenu: (props: Record<string, unknown>) => {
      h.footerProps = props
      return React.createElement("div", { "data-testid": "user-menu-stub" }, "user-menu")
    },
  }
})

import { MobileSidebar } from "@/features/chat/components/layout/sidebar/mobile-sidebar"
import { Sidebar } from "@/features/chat/components/layout/sidebar/sidebar"
import { SidebarActions } from "@/features/chat/components/layout/sidebar/sidebar-actions"
import { SidebarCollapseToggle } from "@/features/chat/components/layout/sidebar/sidebar-collapse-toggle"
import { SidebarFooter } from "@/features/chat/components/layout/sidebar/sidebar-footer"
import { SidebarHeader } from "@/features/chat/components/layout/sidebar/sidebar-header"
import { SidebarHistory } from "@/features/chat/components/layout/sidebar/sidebar-history"
import { SidebarHistoryItem } from "@/features/chat/components/layout/sidebar/sidebar-history-item"
import { SidebarHistoryList } from "@/features/chat/components/layout/sidebar/sidebar-history-list"
import { SidebarHistorySkeleton } from "@/features/chat/components/layout/sidebar/sidebar-history-skeleton"
import { OLDER_CHATS_LOAD_ERROR_MESSAGE } from "@/features/chat/components/layout/constants"

const chatA: ChatSummary = {
  id: "c1",
  title: "First Chat",
  createdAt: "2026-01-01T00:00:00.000Z",
  updatedAt: "2026-01-01T00:00:00.000Z",
} as ChatSummary
const chatB: ChatSummary = { ...chatA, id: "c2", title: "Second Chat" } as ChatSummary

function fakeActions() {
  return {
    actionTarget: null,
    openRename: vi.fn(),
    openDelete: vi.fn(),
    closeDialogs: vi.fn(),
    submitRename: vi.fn(),
    confirmDelete: vi.fn(),
    renamePending: false,
    renameErrorMessage: null,
    deletePending: false,
    deleteErrorMessage: null,
  }
}

function renderWithTooltip(ui: React.ReactNode) {
  return render(<TooltipProvider>{ui}</TooltipProvider>)
}

beforeEach(() => {
  framerMockState.asideProps = []
  h.sheetProps = null
  h.footerProps = null
  h.history.chats = []
  h.history.isPending = false
  h.history.loadError = null
  h.history.isLoadingOlder = false
  h.history.isLoadingOlderError = false
  h.history.activeChatId = null
  h.history.refetchChats.mockClear()
  h.history.loadOlder.mockClear()
  h.sidebar.isOpen = true
  h.sidebar.collapsed = false
  h.sidebar.chatActions = fakeActions() as never
  h.sidebar.toggle.mockClear()
  h.sidebar.openNewChat.mockClear()
  h.mobileSidebar.chatActions = fakeActions() as never
  h.mobileSidebar.open = false
  h.mobileSidebar.setOpen.mockClear()
  h.mobileSidebar.close.mockClear()
  h.mobileSidebar.openNewChat.mockClear()
})

describe("sidebar presentational pieces", () => {
  it("SidebarActions expanded shows text and clicks; collapsed is icon-only with tooltip trigger", async () => {
    const onNewChat = vi.fn()
    const { rerender } = renderWithTooltip(<SidebarActions onNewChat={onNewChat} />)
    await userEvent.click(screen.getByRole("button", { name: /New Chat/ }))
    expect(onNewChat).toHaveBeenCalledTimes(1)
    rerender(
      <TooltipProvider>
        <SidebarActions collapsed onNewChat={onNewChat} />
      </TooltipProvider>,
    )
    const collapsedButton = screen.getByRole("button", { name: "New Chat" })
    expect(collapsedButton.textContent?.trim()).toBe("")
    await userEvent.click(collapsedButton)
    expect(onNewChat).toHaveBeenCalledTimes(2)
  })

  it("SidebarCollapseToggle labels follow collapsed and click toggles", async () => {
    const onToggle = vi.fn()
    const { rerender } = render(<SidebarCollapseToggle collapsed={false} onToggle={onToggle} />)
    await userEvent.click(screen.getByRole("button", { name: "Collapse sidebar" }))
    expect(onToggle).toHaveBeenCalledTimes(1)
    rerender(<SidebarCollapseToggle collapsed onToggle={onToggle} />)
    expect(screen.getByRole("button", { name: "Expand sidebar" })).toBeInTheDocument()
  })

  it("SidebarHeader variants: toggle only when expanded with handler; wordmark hidden when collapsed", () => {
    const onToggle = vi.fn()
    const { rerender } = render(<SidebarHeader onToggle={onToggle} />)
    expect(screen.getByText("Detect AI")).toBeInTheDocument()
    expect(screen.getByRole("button", { name: "Collapse sidebar" })).toBeInTheDocument()
    rerender(<SidebarHeader collapsed onToggle={onToggle} />)
    expect(screen.queryByText("Detect AI")).toBeNull()
    expect(screen.queryByRole("button", { name: "Collapse sidebar" })).toBeNull()
    rerender(<SidebarHeader />)
    expect(screen.queryByRole("button", { name: "Collapse sidebar" })).toBeNull()
  })

  it("SidebarFooter forwards collapsed/onNavigate to UserMenu", () => {
    const onNavigate = vi.fn()
    render(<SidebarFooter collapsed onNavigate={onNavigate} />)
    expect(h.footerProps).toMatchObject({ collapsed: true, onNavigate })
  })

  it("SidebarHistorySkeleton announces loading", () => {
    render(<SidebarHistorySkeleton />)
    expect(screen.getByRole("status")).toHaveTextContent("Loading chats...")
  })
})

describe("SidebarHistoryItem and menu", () => {
  it("link href uses chat route, active marks aria-current, click navigates", async () => {
    const onNavigate = vi.fn()
    render(
      <SidebarHistoryItem
        chat={chatA}
        isActive
        onNavigate={onNavigate}
        onRenameRequest={vi.fn()}
        onDeleteRequest={vi.fn()}
      />,
    )
    const link = screen.getByRole("link", { name: "First Chat" })
    expect(link).toHaveAttribute("href", "/chat/c1")
    expect(link).toHaveAttribute("aria-current", "page")
    await userEvent.click(link)
    expect(onNavigate).toHaveBeenCalledTimes(1)
  })

  it("inactive item has no aria-current; menu rename/delete call requests with the chat", async () => {
    const onRenameRequest = vi.fn()
    const onDeleteRequest = vi.fn()
    render(
      <SidebarHistoryItem
        chat={chatB}
        isActive={false}
        onRenameRequest={onRenameRequest}
        onDeleteRequest={onDeleteRequest}
      />,
    )
    expect(screen.getByRole("link", { name: "Second Chat" })).not.toHaveAttribute("aria-current")
    await userEvent.click(screen.getByRole("button", { name: "Actions for Second Chat" }))
    await userEvent.click(screen.getByRole("button", { name: /Rename/ }))
    expect(onRenameRequest).toHaveBeenCalledWith(chatB)
    await userEvent.click(screen.getByRole("button", { name: /Delete/ }))
    expect(onDeleteRequest).toHaveBeenCalledWith(chatB)
  })
})

describe("SidebarHistoryList direct", () => {
  function renderList(over: Partial<React.ComponentProps<typeof SidebarHistoryList>> = {}) {
    return render(
      <SidebarHistoryList
        chats={[chatA, chatB]}
        activeChatId="c1"
        sentinelRef={createRef<HTMLDivElement>()}
        isLoadingOlder={false}
        isLoadingOlderError={false}
        onLoadOlder={vi.fn()}
        onRenameRequest={vi.fn()}
        onDeleteRequest={vi.fn()}
        {...over}
      />,
    )
  }

  it("renders chats with the active one marked", () => {
    renderList()
    expect(screen.getByRole("link", { name: "First Chat" })).toHaveAttribute("aria-current", "page")
    expect(screen.getByRole("link", { name: "Second Chat" })).not.toHaveAttribute("aria-current")
  })

  it("loading older shows the row and suppresses the older-error pill", () => {
    renderList({ isLoadingOlder: true, isLoadingOlderError: true })
    expect(screen.getByText("Loading older chats…")).toBeInTheDocument()
    expect(screen.queryByText(OLDER_CHATS_LOAD_ERROR_MESSAGE)).toBeNull()
  })

  it("older error pill retry button calls onLoadOlder", async () => {
    const onLoadOlder = vi.fn()
    renderList({ isLoadingOlderError: true, onLoadOlder })
    expect(screen.getByText(OLDER_CHATS_LOAD_ERROR_MESSAGE)).toBeInTheDocument()
    await userEvent.click(screen.getByRole("button", { name: "Try again" }))
    expect(onLoadOlder).toHaveBeenCalledTimes(1)
  })
})

describe("SidebarHistory facade states (hook mocked)", () => {
  it("collapsed renders only the divider", () => {
    render(<SidebarHistory collapsed onRenameRequest={vi.fn()} onDeleteRequest={vi.fn()} />)
    expect(screen.queryByText("Recent Chats")).toBeNull()
  })

  it("pending renders skeleton; empty renders No chats yet", () => {
    h.history.isPending = true
    const { rerender } = render(
      <SidebarHistory onRenameRequest={vi.fn()} onDeleteRequest={vi.fn()} />,
    )
    expect(screen.getByRole("status")).toHaveTextContent("Loading chats...")
    h.history.isPending = false
    rerender(<SidebarHistory onRenameRequest={vi.fn()} onDeleteRequest={vi.fn()} />)
    expect(screen.getByText("No chats yet")).toBeInTheDocument()
  })

  it("load error with no chats shows retry pill wired to refetch", async () => {
    h.history.loadError = new Error("down")
    render(<SidebarHistory onRenameRequest={vi.fn()} onDeleteRequest={vi.fn()} />)
    expect(screen.getByText("Couldn’t load chats.")).toBeInTheDocument()
    await userEvent.click(screen.getByRole("button", { name: "Try again" }))
    expect(h.history.refetchChats).toHaveBeenCalledTimes(1)
  })

  it("load error with existing chats falls through to the list", () => {
    h.history.loadError = new Error("down")
    h.history.chats = [chatA]
    render(<SidebarHistory onRenameRequest={vi.fn()} onDeleteRequest={vi.fn()} />)
    expect(screen.getByRole("link", { name: "First Chat" })).toBeInTheDocument()
  })

  it("normal list forwards navigate/rename/delete requests", async () => {
    const onNavigate = vi.fn()
    const onRenameRequest = vi.fn()
    const onDeleteRequest = vi.fn()
    h.history.chats = [chatA]
    render(
      <SidebarHistory
        onNavigate={onNavigate}
        onRenameRequest={onRenameRequest}
        onDeleteRequest={onDeleteRequest}
      />,
    )
    await userEvent.click(screen.getByRole("link", { name: "First Chat" }))
    expect(onNavigate).toHaveBeenCalledTimes(1)
    await userEvent.click(screen.getByRole("button", { name: /Rename/ }))
    expect(onRenameRequest).toHaveBeenCalledWith(chatA)
    await userEvent.click(screen.getByRole("button", { name: /Delete/ }))
    expect(onDeleteRequest).toHaveBeenCalledWith(chatA)
  })
})

describe("Sidebar and MobileSidebar facades (hooks mocked)", () => {
  it("Sidebar open animates to open width, header toggle and new-chat wired", async () => {
    renderWithTooltip(<Sidebar />)
    expect(framerMockState.asideProps[0].animate).toEqual({ width: 260 })
    await userEvent.click(screen.getByRole("button", { name: "Collapse sidebar" }))
    expect(h.sidebar.toggle).toHaveBeenCalledTimes(1)
    await userEvent.click(screen.getByRole("button", { name: /New Chat/ }))
    expect(h.sidebar.openNewChat).toHaveBeenCalledTimes(1)
  })

  it("Sidebar closed animates to collapsed width and shows the expand toggle row", () => {
    h.sidebar.isOpen = false
    h.sidebar.collapsed = true
    renderWithTooltip(<Sidebar />)
    expect(framerMockState.asideProps[0].animate).toEqual({ width: 60 })
    expect(screen.getByRole("button", { name: "Expand sidebar" })).toBeInTheDocument()
  })

  it("MobileSidebar header buttons wired; sheet content includes history and footer with close on navigate", async () => {
    h.history.chats = [chatA]
    renderWithTooltip(<MobileSidebar />)
    expect(screen.getByRole("button", { name: "Open navigation" })).toBeInTheDocument()
    await userEvent.click(screen.getByRole("button", { name: "New chat" }))
    expect(h.mobileSidebar.openNewChat).toHaveBeenCalledTimes(1)
    // sheet content (mock passthrough) contains history list content
    expect(screen.getByRole("link", { name: "First Chat" })).toBeInTheDocument()
    await userEvent.click(screen.getByRole("link", { name: "First Chat" }))
    expect(h.mobileSidebar.close).toHaveBeenCalledTimes(1)
    expect(h.footerProps?.onNavigate).toBe(h.mobileSidebar.close)
    const setOpen = h.sheetProps?.onOpenChange as (v: boolean) => void
    setOpen(true)
    expect(h.mobileSidebar.setOpen).toHaveBeenCalledWith(true)
  })
})
