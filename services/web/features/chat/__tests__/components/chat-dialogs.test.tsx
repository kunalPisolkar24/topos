import { fireEvent, render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { act } from "react"
import { beforeEach, describe, expect, it, vi } from "vitest"

const h = vi.hoisted(() => ({
  isMobile: false,
  dialogProps: null as Record<string, unknown> | null,
  drawerProps: null as Record<string, unknown> | null,
  alertProps: null as Record<string, unknown> | null,
}))

vi.mock("@/hooks/use-mobile", () => ({
  useIsMobile: () => h.isMobile,
}))

vi.mock("@/components/ui/dialog", async () => {
  const React = await import("react")
  const { passthroughFactory } = await import("@/__tests__/support/mock-factories")
  const passthrough = passthroughFactory()
  return {
    Dialog: (props: Record<string, unknown>) => {
      h.dialogProps = props
      return React.createElement(React.Fragment, null, props.children as React.ReactNode)
    },
    DialogContent: passthrough("div"),
    DialogHeader: passthrough("div"),
    DialogFooter: passthrough("div"),
    DialogTitle: passthrough("h2"),
    DialogDescription: passthrough("p"),
  }
})

vi.mock("@/components/ui/drawer", async () => {
  const React = await import("react")
  const { drawerCloseMock, passthroughFactory } = await import("@/__tests__/support/mock-factories")
  const passthrough = passthroughFactory()
  return {
    Drawer: (props: Record<string, unknown>) => {
      h.drawerProps = props
      return React.createElement(React.Fragment, null, props.children as React.ReactNode)
    },
    DrawerContent: passthrough("div"),
    DrawerHeader: passthrough("div"),
    DrawerFooter: passthrough("div"),
    DrawerTitle: passthrough("h2"),
    DrawerDescription: passthrough("p"),
    DrawerClose: drawerCloseMock,
  }
})

vi.mock("@/components/ui/alert-dialog", async () => {
  const React = await import("react")
  const { passthroughFactory } = await import("@/__tests__/support/mock-factories")
  const passthrough = passthroughFactory()
  return {
    AlertDialog: (props: Record<string, unknown>) => {
      h.alertProps = props
      return React.createElement(React.Fragment, null, props.children as React.ReactNode)
    },
    AlertDialogContent: passthrough("div"),
    AlertDialogHeader: passthrough("div"),
    AlertDialogFooter: passthrough("div"),
    AlertDialogTitle: passthrough("h2"),
    AlertDialogDescription: passthrough("p"),
    AlertDialogCancel: passthrough("button"),
  }
})

import { ChatActionDialogs } from "@/features/chat/components/layout/chat-action-dialogs/chat-action-dialogs"
import { DeleteChatDialog } from "@/features/chat/components/layout/chat-action-dialogs/delete-chat-dialog"
import { DialogError } from "@/features/chat/components/layout/chat-action-dialogs/dialog-error"
import { RenameChatDialog } from "@/features/chat/components/layout/chat-action-dialogs/rename-chat-dialog"
import { MAX_CHAT_TITLE_LENGTH } from "@/features/chat/constants"
import type { UseChatActionsReturn } from "@/features/chat/hooks/actions/interfaces"
import { displayTitle } from "@/features/chat/utils/chat/display-title"
import type { ChatSummary } from "@/lib/users/types"

const chat: ChatSummary = {
  id: "chat-42",
  title: "My Draft Essay",
  createdAt: "2026-01-01T00:00:00.000Z",
  updatedAt: "2026-01-02T00:00:00.000Z",
} as ChatSummary

function renameProps(over: Partial<React.ComponentProps<typeof RenameChatDialog>> = {}) {
  return {
    chat,
    isPending: false,
    errorMessage: null as string | null,
    onClose: vi.fn(),
    onSubmit: vi.fn(),
    ...over,
  }
}

function deleteProps(over: Partial<React.ComponentProps<typeof DeleteChatDialog>> = {}) {
  return {
    chat,
    isPending: false,
    errorMessage: null as string | null,
    onClose: vi.fn(),
    onConfirm: vi.fn(),
    ...over,
  }
}

beforeEach(() => {
  h.isMobile = false
  h.dialogProps = null
  h.drawerProps = null
  h.alertProps = null
})

describe("RenameChatDialog desktop", () => {
  it("draft starts at chat title with count hint; Save disabled unchanged, enabled after edit, submits trimmed title", async () => {
    const props = renameProps()
    render(<RenameChatDialog {...props} />)
    const input = screen.getByLabelText("Title")
    expect(input).toHaveValue("My Draft Essay")
    expect(screen.getByText(`14/${MAX_CHAT_TITLE_LENGTH}`)).toBeInTheDocument()
    const save = screen.getByRole("button", { name: /Save/ })
    expect(save).toBeDisabled()

    await userEvent.clear(input)
    expect(save).toBeDisabled()
    await userEvent.type(input, "  New Title  ")
    expect(save).toBeEnabled()
    await userEvent.click(save)
    expect(props.onSubmit).toHaveBeenCalledWith("New Title")
  })

  it("whitespace-only draft cannot submit; focus selects existing text", async () => {
    const props = renameProps()
    render(<RenameChatDialog {...props} />)
    const input = screen.getByLabelText("Title") as HTMLInputElement
    fireEvent.focus(input)
    expect(input.selectionStart).toBe(0)
    expect(input.selectionEnd).toBe(input.value.length)
    await userEvent.clear(input)
    await userEvent.type(input, "   ")
    expect(screen.getByRole("button", { name: /Save/ })).toBeDisabled()
  })

  it("pending disables input and buttons with Saving label; error text shows; cancel calls onClose", async () => {
    const props = renameProps({ isPending: true, errorMessage: "rename failed" })
    render(<RenameChatDialog {...props} />)
    expect(screen.getByLabelText("Title")).toBeDisabled()
    expect(screen.getByRole("button", { name: /Saving/ })).toBeDisabled()
    expect(screen.getByRole("alert")).toHaveTextContent("rename failed")
    const cancel = screen.getByRole("button", { name: "Cancel" })
    expect(cancel).toBeDisabled()
  })

  it("cancel calls onClose when not pending", async () => {
    const props = renameProps()
    render(<RenameChatDialog {...props} />)
    await userEvent.click(screen.getByRole("button", { name: "Cancel" }))
    expect(props.onClose).toHaveBeenCalledTimes(1)
  })

  it("open-change to closed calls onClose only when not pending", () => {
    const props = renameProps()
    render(<RenameChatDialog {...props} />)
    const onOpenChange = h.dialogProps?.onOpenChange as (v: boolean) => void
    act(() => onOpenChange(true))
    expect(props.onClose).not.toHaveBeenCalled()
    act(() => onOpenChange(false))
    expect(props.onClose).toHaveBeenCalledTimes(1)
  })

  it("open-change while pending does not close", () => {
    const props = renameProps({ isPending: true })
    render(<RenameChatDialog {...props} />)
    const onOpenChange = h.dialogProps?.onOpenChange as (v: boolean) => void
    act(() => onOpenChange(false))
    expect(props.onClose).not.toHaveBeenCalled()
  })
})

describe("RenameChatDialog mobile drawer", () => {
  it("renders drawer variant with same field wiring", async () => {
    h.isMobile = true
    const props = renameProps()
    render(<RenameChatDialog {...props} />)
    expect(screen.getByText("Rename chat")).toBeInTheDocument()
    expect(screen.getByText("Pick a new title for this chat. It shows in your chat history.")).toBeInTheDocument()
    const input = screen.getByLabelText("Title")
    await userEvent.type(input, "!")
    await userEvent.click(screen.getByRole("button", { name: /Save/ }))
    expect(props.onSubmit).toHaveBeenCalledWith("My Draft Essay!")
  })
})

describe("DeleteChatDialog", () => {
  it("desktop shows quoted display title, confirm wires onConfirm, cancel present", async () => {
    const props = deleteProps()
    render(<DeleteChatDialog {...props} />)
    expect(screen.getByText("Delete this chat?")).toBeInTheDocument()
    expect(screen.getByText(new RegExp(displayTitle(chat.title)))).toBeInTheDocument()
    await userEvent.click(screen.getByRole("button", { name: /Delete/ }))
    expect(props.onConfirm).toHaveBeenCalledTimes(1)
    expect(screen.getByRole("button", { name: "Cancel" })).toBeInTheDocument()
  })

  it("pending shows Deleting label, disables confirm/cancel, shows error, blocks close", () => {
    const props = deleteProps({ isPending: true, errorMessage: "delete failed" })
    render(<DeleteChatDialog {...props} />)
    expect(screen.getByRole("button", { name: /Deleting/ })).toBeDisabled()
    expect(screen.getByRole("button", { name: "Cancel" })).toBeDisabled()
    expect(screen.getByRole("alert")).toHaveTextContent("delete failed")
    const onOpenChange = h.alertProps?.onOpenChange as (v: boolean) => void
    act(() => onOpenChange(false))
    expect(props.onClose).not.toHaveBeenCalled()
  })

  it("mobile drawer branch renders and confirms", async () => {
    h.isMobile = true
    const props = deleteProps()
    render(<DeleteChatDialog {...props} />)
    expect(screen.getByText("Delete this chat?")).toBeInTheDocument()
    await userEvent.click(screen.getByRole("button", { name: /Delete/ }))
    expect(props.onConfirm).toHaveBeenCalledTimes(1)
    const onOpenChange = h.drawerProps?.onOpenChange as (v: boolean) => void
    act(() => onOpenChange(false))
    expect(props.onClose).toHaveBeenCalledTimes(1)
  })
})

describe("DialogError and ChatActionDialogs composition", () => {
  it("DialogError renders nothing without message and mobile padding class with it", () => {
    const { container, rerender } = render(<DialogError message={null} isMobile={false} />)
    expect(container).toBeEmptyDOMElement()
    rerender(<DialogError message="oops" isMobile />)
    expect(screen.getByRole("alert")).toHaveClass("px-6")
    rerender(<DialogError message="oops" isMobile={false} />)
    expect(screen.getByRole("alert")).not.toHaveClass("px-6")
  })

  function fakeActions(over: Partial<UseChatActionsReturn> = {}): UseChatActionsReturn {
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
      ...over,
    }
  }

  it("no target renders nothing; rename target mounts rename dialog with pending/error wiring", () => {
    const { container, rerender } = render(<ChatActionDialogs actions={fakeActions()} />)
    expect(container).toBeEmptyDOMElement()
    rerender(
      <ChatActionDialogs
        actions={fakeActions({
          actionTarget: { kind: "rename", chat },
          renamePending: true,
          renameErrorMessage: "rename broke",
        })}
      />,
    )
    expect(screen.getByText("Rename chat")).toBeInTheDocument()
    expect(screen.getByRole("alert")).toHaveTextContent("rename broke")
    expect(screen.getByRole("button", { name: /Saving/ })).toBeDisabled()
  })

  it("delete target mounts delete dialog with pending/error wiring and confirm handler", async () => {
    const actions = fakeActions({
      actionTarget: { kind: "delete", chat },
      deleteErrorMessage: "delete broke",
    })
    render(<ChatActionDialogs actions={actions} />)
    expect(screen.getByText("Delete this chat?")).toBeInTheDocument()
    expect(screen.getByRole("alert")).toHaveTextContent("delete broke")
    await userEvent.click(screen.getByRole("button", { name: /Delete/ }))
    expect(actions.confirmDelete).toHaveBeenCalledTimes(1)
  })
})
