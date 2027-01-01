import { act, renderHook, waitFor } from "@testing-library/react"
import { InfiniteData } from "@tanstack/react-query"
import { beforeEach, describe, expect, it, vi } from "vitest"

import { useChatActions } from "@/features/chat/hooks/actions/use-chat-actions"
import { useConfirmDeleteChat } from "@/features/chat/hooks/actions/use-confirm-delete-chat"
import { useDeleteChat } from "@/features/chat/hooks/actions/use-delete-chat"
import { useDeleteChatDialog } from "@/features/chat/hooks/actions/use-delete-chat-dialog"
import { useDialogOpenChange } from "@/features/chat/hooks/actions/use-dialog-open-change"
import { useRenameChat } from "@/features/chat/hooks/actions/use-rename-chat"
import { useRenameChatDialog } from "@/features/chat/hooks/actions/use-rename-chat-dialog"
import { deleteChat } from "@/features/chat/services/chats/delete-chat"
import { renameChat } from "@/features/chat/services/chats/rename-chat"
import type { ChatListPage } from "@/features/chat/services/chats/interfaces"
import { AuthedFetchError } from "@/features/settings/services/query-fetcher"
import type { ChatSummary } from "@/lib/users/types"
import { createTestQueryClient, queryClientWrapper } from "@/__tests__/support/test-utils"

const mocks = vi.hoisted(() => ({
  deleteChat: vi.fn(),
  renameChat: vi.fn(),
  pathname: "/chat",
  replace: vi.fn(),
  isMobile: false,
}))

vi.mock("@/features/chat/services/chats/delete-chat", () => ({ deleteChat: mocks.deleteChat }))
vi.mock("@/features/chat/services/chats/rename-chat", () => ({ renameChat: mocks.renameChat }))
vi.mock("next-auth/react", () => ({ signOut: vi.fn() }))
vi.mock("next/navigation", () => ({
  usePathname: () => mocks.pathname,
  useRouter: () => ({ replace: mocks.replace, push: vi.fn(), back: vi.fn() }),
}))
vi.mock("@/hooks/use-mobile", () => ({ useIsMobile: () => mocks.isMobile }))

const chat = (id: string, title = "Chat"): ChatSummary => ({ id, title, updatedAt: null })

function listData(client: ReturnType<typeof createTestQueryClient>, chats: ChatSummary[]) {
  client.setQueryData<InfiniteData<ChatListPage>>(["chat-list"], {
    pages: [{ chats, nextCursor: "c" }, { chats: chats.slice(1), nextCursor: undefined }],
    pageParams: [undefined, "c"],
  })
}

function render<T>(hook: () => T, client = createTestQueryClient()) {
  return { client, ...renderHook(hook, { wrapper: queryClientWrapper(client) }) }
}

beforeEach(() => {
  mocks.deleteChat.mockReset()
  mocks.renameChat.mockReset()
  mocks.pathname = "/chat"
  mocks.replace.mockClear()
  mocks.isMobile = false
})

describe("useRenameChat", () => {
  it("renames in the chat-list cache on success", async () => {
    mocks.renameChat.mockResolvedValue({ id: "c1", title: "Renamed", updatedAt: "t" })
    const client = createTestQueryClient()
    listData(client, [chat("c1", "Old"), chat("c2")])
    const { result } = render(() => useRenameChat(), client)

    let summary: ChatSummary | undefined
    await act(async () => {
      summary = await result.current.renameChat({ chatId: "c1", title: "Renamed" })
    })
    expect(summary).toMatchObject({ title: "Renamed" })
    const data = client.getQueryData<InfiniteData<ChatListPage>>(["chat-list"])
    expect(data?.pages[0]?.chats.map((c) => c.title)).toEqual(["Renamed", "Chat"])
    expect(renameChat).toHaveBeenCalledWith(client, "c1", "Renamed")
  })

  it("maps invalid_argument errors and resets", async () => {
    mocks.renameChat.mockRejectedValue(new AuthedFetchError("Unable to load data", "invalid_argument"))
    const { result } = render(() => useRenameChat())
    await act(async () => {
      await expect(result.current.renameChat({ chatId: "c1", title: "x" })).rejects.toThrow()
    })
    await waitFor(() =>
      expect(result.current.errorMessage).toBe("Titles must be between 1 and 200 characters."),
    )
    act(() => result.current.reset())
    await waitFor(() => expect(result.current.errorMessage).toBeNull())
  })

  it("falls back to the generic rename message", async () => {
    mocks.renameChat.mockRejectedValue(new Error("boom"))
    const { result } = render(() => useRenameChat())
    await act(async () => {
      await expect(result.current.renameChat({ chatId: "c1", title: "x" })).rejects.toThrow()
    })
    await waitFor(() =>
      expect(result.current.errorMessage).toBe("Unable to rename this chat. Please try again."),
    )
  })
})

describe("useDeleteChat", () => {
  it("removes the chat from list pages and drops its cached history", async () => {
    mocks.deleteChat.mockResolvedValue(undefined)
    const client = createTestQueryClient()
    listData(client, [chat("c1"), chat("c2"), chat("c3")])
    const removeSpy = vi.spyOn(client, "removeQueries")
    const { result } = render(() => useDeleteChat(), client)

    await act(async () => result.current.deleteChat("c2"))
    const data = client.getQueryData<InfiniteData<ChatListPage>>(["chat-list"])
    expect(data?.pages[0]?.chats.map((c) => c.id)).toEqual(["c1", "c3"])
    expect(removeSpy).toHaveBeenCalledWith({ queryKey: ["chat", "c2"] })
    expect(deleteChat).toHaveBeenCalledWith(client, "c2")
  })

  it("maps not_found errors to the gone-copy", async () => {
    mocks.deleteChat.mockRejectedValue(new AuthedFetchError("Unable to load data", "not_found"))
    const { result } = render(() => useDeleteChat())
    await act(async () => {
      await expect(result.current.deleteChat("c1")).rejects.toThrow()
    })
    await waitFor(() => expect(result.current.errorMessage).toBe("That chat no longer exists."))
  })
})

describe("useConfirmDeleteChat", () => {
  function setup(pathname: string, deleteImpl: () => Promise<void>) {
    mocks.pathname = pathname
    const closeDialogs = vi.fn()
    const onNavigate = vi.fn()
    const deleteChatFn = vi.fn(deleteImpl)
    const rendered = renderHook(() =>
      useConfirmDeleteChat({
        actionTarget: { chat: chat("c1"), kind: "delete" },
        deleteChat: deleteChatFn,
        closeDialogs,
        onNavigate,
      }),
    )
    return { closeDialogs, onNavigate, deleteChatFn, ...rendered }
  }

  it("closes and routes home only when the deleted chat was active", async () => {
    const active = setup("/chat/c1", async () => undefined)
    act(() => active.result.current.confirmDelete())
    await waitFor(() => expect(active.closeDialogs).toHaveBeenCalled())
    expect(active.onNavigate).toHaveBeenCalled()
    expect(mocks.replace).toHaveBeenCalledWith("/chat")

    mocks.replace.mockClear()
    const inactive = setup("/chat/other", async () => undefined)
    act(() => inactive.result.current.confirmDelete())
    await waitFor(() => expect(inactive.closeDialogs).toHaveBeenCalled())
    expect(inactive.onNavigate).not.toHaveBeenCalled()
    expect(mocks.replace).not.toHaveBeenCalled()
  })

  it("stays put when deletion fails or the target is not a delete", async () => {
    const failing = setup("/chat/c1", async () => {
      throw new Error("boom")
    })
    act(() => failing.result.current.confirmDelete())
    await act(async () => undefined)
    expect(failing.closeDialogs).not.toHaveBeenCalled()
    expect(mocks.replace).not.toHaveBeenCalled()

    const wrongKind = renderHook(() =>
      useConfirmDeleteChat({
        actionTarget: { chat: chat("c1"), kind: "rename" },
        deleteChat: vi.fn(async () => undefined),
        closeDialogs: vi.fn(),
      }),
      { wrapper: queryClientWrapper(createTestQueryClient()) },
    )
    act(() => wrongKind.result.current.confirmDelete())
    expect(mocks.replace).not.toHaveBeenCalled()
  })
})

describe("useChatActions facade", () => {
  it("opens targets, submits rename (closing on success, staying open on failure), deletes via confirm", async () => {
    mocks.pathname = "/chat/c1"
    mocks.renameChat.mockResolvedValue(chat("c1", "New"))
    mocks.deleteChat.mockResolvedValue(undefined)
    const onNavigate = vi.fn()
    const { result } = render(() => useChatActions({ onNavigate }))

    expect(result.current.actionTarget).toBeNull()
    act(() => result.current.openRename(chat("c1", "Old")))
    expect(result.current.actionTarget).toMatchObject({ kind: "rename" })

    act(() => result.current.submitRename("New"))
    await waitFor(() => expect(result.current.actionTarget).toBeNull())
    expect(renameChat).toHaveBeenCalledWith(expect.anything(), "c1", "New")

    act(() => result.current.openRename(chat("c1")))
    mocks.renameChat.mockRejectedValueOnce(new Error("boom"))
    act(() => result.current.submitRename("Nope"))
    await waitFor(() => expect(result.current.renameErrorMessage).not.toBeNull())
    expect(result.current.actionTarget).toMatchObject({ kind: "rename" })

    act(() => result.current.closeDialogs())
    expect(result.current.actionTarget).toBeNull()
    expect(result.current.renameErrorMessage).toBeNull()

    act(() => result.current.openDelete(chat("c1")))
    act(() => result.current.submitRename("ignored"))
    expect(renameChat).toHaveBeenCalledTimes(2)
    act(() => result.current.confirmDelete())
    await waitFor(() => expect(result.current.actionTarget).toBeNull())
    expect(deleteChat).toHaveBeenCalledWith(expect.anything(), "c1")
    expect(onNavigate).toHaveBeenCalled()
    expect(mocks.replace).toHaveBeenCalledWith("/chat")
    expect(result.current.deleteErrorMessage).toBeNull()
  })
})

describe("dialog hooks", () => {
  it("useDialogOpenChange only closes on close-when-idle", () => {
    const onClose = vi.fn()
    const { result, rerender } = renderHook(
      ({ pending }: { pending: boolean }) => useDialogOpenChange({ isPending: pending, onClose }),
      { initialProps: { pending: false } },
    )
    act(() => result.current.handleOpenChange(true))
    expect(onClose).not.toHaveBeenCalled()
    act(() => result.current.handleOpenChange(false))
    expect(onClose).toHaveBeenCalledTimes(1)

    rerender({ pending: true })
    act(() => result.current.handleOpenChange(false))
    expect(onClose).toHaveBeenCalledTimes(1)
  })

  it("useDeleteChatDialog combines mobile flag with the open-change guard", () => {
    mocks.isMobile = true
    const onClose = vi.fn()
    const { result } = renderHook(() => useDeleteChatDialog({ isPending: false, onClose }))
    expect(result.current.isMobile).toBe(true)
    act(() => result.current.handleOpenChange(false))
    expect(onClose).toHaveBeenCalled()
  })

  it("useRenameChatDialog tracks draft, validity vs original, submit and focus-select", () => {
    const onSubmit = vi.fn()
    const onClose = vi.fn()
    const { result } = renderHook(() =>
      useRenameChatDialog({ chat: chat("c1", "Old title"), isPending: false, onClose, onSubmit }),
    )
    expect(result.current.draftTitle).toBe("Old title")
    expect(result.current.canSubmit).toBe(false)
    expect(result.current.titleCount).toBe(9)

    act(() =>
      result.current.handleTitleChange({ target: { value: "  " } } as never),
    )
    expect(result.current.canSubmit).toBe(false)

    act(() =>
      result.current.handleTitleChange({ target: { value: "  New title  " } } as never),
    )
    expect(result.current.canSubmit).toBe(true)
    expect(result.current.titleCount).toBe(9)

    const preventDefault = vi.fn()
    act(() => result.current.handleSubmit({ preventDefault } as never))
    expect(preventDefault).toHaveBeenCalled()
    expect(onSubmit).toHaveBeenCalledWith("New title")

    const select = vi.fn()
    act(() => result.current.handleTitleFocus({ target: { select } } as never))
    expect(select).toHaveBeenCalled()
  })

  it("useRenameChatDialog blocks submit when unchanged/pending or invalid", () => {
    const onSubmit = vi.fn()
    const { result, rerender } = renderHook(
      ({ pending }: { pending: boolean }) =>
        useRenameChatDialog({ chat: chat("c1", "Old"), isPending: pending, onClose: vi.fn(), onSubmit }),
      { initialProps: { pending: false } },
    )
    act(() => result.current.handleSubmit({ preventDefault: vi.fn() } as never))
    expect(onSubmit).not.toHaveBeenCalled()

    act(() => result.current.handleTitleChange({ target: { value: "New" } } as never))
    rerender({ pending: true })
    expect(result.current.canSubmit).toBe(false)
    act(() => result.current.handleSubmit({ preventDefault: vi.fn() } as never))
    expect(onSubmit).not.toHaveBeenCalled()
  })
})
