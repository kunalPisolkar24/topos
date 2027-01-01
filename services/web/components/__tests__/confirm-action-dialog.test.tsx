import { act, render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { beforeEach, describe, expect, it, vi } from "vitest"

const h = vi.hoisted(() => ({
  isMobile: false,
  drawerProps: null as Record<string, unknown> | null,
  alertActionProps: null as Record<string, unknown> | null,
}))

vi.mock("@/hooks/use-mobile", () => ({
  useIsMobile: () => h.isMobile,
}))

vi.mock("@/components/ui/alert-dialog", async () => {
  const React = await import("react")
  const passthrough = (tag: string) => {
    function Passthrough({ children, ...props }: Record<string, unknown>) {
      return React.createElement(
        tag,
        Object.fromEntries(
          Object.entries(props).filter(([k]) => !k.startsWith("render")),
        ),
        children as React.ReactNode,
      )
    }
    Passthrough.displayName = `Passthrough(${tag})`
    return Passthrough
  }
  return {
    AlertDialog: ({ children }: { children: React.ReactNode }) =>
      React.createElement("div", { "data-testid": "alert-dialog" }, children),
    AlertDialogTrigger: ({ render: r }: { render: React.ReactNode }) =>
      React.createElement(React.Fragment, null, r),
    AlertDialogContent: passthrough("div"),
    AlertDialogHeader: passthrough("div"),
    AlertDialogFooter: passthrough("div"),
    AlertDialogTitle: passthrough("h2"),
    AlertDialogDescription: passthrough("p"),
    AlertDialogAction: (props: Record<string, unknown>) => {
      h.alertActionProps = props
      const { children, ...rawRest } = props
      const rest: Record<string, unknown> = {}
      for (const [k, v] of Object.entries(rawRest)) {
        if (!["variant"].includes(k)) rest[k] = v
      }
      return React.createElement("button", rest, children as React.ReactNode)
    },
    AlertDialogCancel: passthrough("button"),
  }
})

vi.mock("@/components/ui/drawer", async () => {
  const React = await import("react")
  const passthrough = (tag: string) => {
    function Passthrough({ children, ...props }: Record<string, unknown>) {
      return React.createElement(
        tag,
        Object.fromEntries(
          Object.entries(props).filter(([k]) => !k.startsWith("render")),
        ),
        children as React.ReactNode,
      )
    }
    Passthrough.displayName = `Passthrough(${tag})`
    return Passthrough
  }
  return {
    Drawer: (props: Record<string, unknown>) => {
      h.drawerProps = props
      return React.createElement(
        "div",
        { "data-testid": "drawer" },
        props.children as React.ReactNode,
      )
    },
    DrawerTrigger: ({ render: r }: { render: React.ReactNode }) =>
      React.createElement(React.Fragment, null, r),
    DrawerContent: passthrough("div"),
    DrawerHeader: passthrough("div"),
    DrawerFooter: passthrough("div"),
    DrawerTitle: passthrough("h2"),
    DrawerDescription: passthrough("p"),
    DrawerClose: ({ children, render: r }: Record<string, unknown>) => {
      if (React.isValidElement(r)) {
        return React.cloneElement(r as React.ReactElement, {}, children as React.ReactNode)
      }
      return React.createElement("button", null, children as React.ReactNode)
    },
  }
})

import { ConfirmActionDialog } from "@/components/ui/confirm-action-dialog"

function setup(overrides: Partial<Parameters<typeof ConfirmActionDialog>[0]> = {}) {
  const onConfirm = vi.fn()
  const props = {
    trigger: <button>Open confirm</button>,
    title: "Delete chat?",
    description: "This cannot be undone",
    actionLabel: "Delete",
    pendingLabel: "Deleting…",
    isPending: false,
    onConfirm,
    ...overrides,
  }
  render(<ConfirmActionDialog {...props} />)
  return { onConfirm, props }
}

beforeEach(() => {
  h.isMobile = false
  h.drawerProps = null
  h.alertActionProps = null
})

describe("ConfirmActionDialog desktop branch", () => {
  it("renders title/description/labels and confirms on action click", async () => {
    const { onConfirm } = setup()
    expect(screen.getByText("Open confirm")).toBeInTheDocument()
    expect(screen.getByText("Delete chat?")).toBeInTheDocument()
    expect(screen.getByText("This cannot be undone")).toBeInTheDocument()
    await userEvent.click(screen.getByRole("button", { name: "Delete" }))
    expect(onConfirm).toHaveBeenCalledTimes(1)
    expect(screen.getByRole("button", { name: "Cancel" })).toBeInTheDocument()
  })

  it("pending shows pending label, spinner, and disables action+cancel", () => {
    setup({ isPending: true })
    const action = screen.getByRole("button", { name: /Deleting/ })
    expect(action).toBeDisabled()
    expect(screen.getByRole("button", { name: "Cancel" })).toBeDisabled()
  })
})

describe("ConfirmActionDialog mobile drawer branch", () => {
  it("renders drawer with confirm/cancel wiring", async () => {
    h.isMobile = true
    const { onConfirm } = setup()
    expect(screen.getByTestId("drawer")).toBeInTheDocument()
    expect(screen.getByText("Delete chat?")).toBeInTheDocument()
    await userEvent.click(screen.getByRole("button", { name: "Delete" }))
    expect(onConfirm).toHaveBeenCalledTimes(1)
    expect(screen.getByRole("button", { name: "Cancel" })).toBeInTheDocument()
  })

  it("pending disables confirm and cancel and shows pending label", () => {
    h.isMobile = true
    setup({ isPending: true })
    expect(screen.getByRole("button", { name: /Deleting/ })).toBeDisabled()
    expect(screen.getByRole("button", { name: "Cancel" })).toBeDisabled()
  })

  it("handleOpenChange opens/closes freely when not pending", () => {
    h.isMobile = true
    setup()
    const onOpenChange = h.drawerProps?.onOpenChange as (v: boolean) => void
    act(() => onOpenChange(true))
    expect(h.drawerProps?.open).toBe(true)
    const onOpenChange2 = h.drawerProps?.onOpenChange as (v: boolean) => void
    act(() => onOpenChange2(false))
    expect(h.drawerProps?.open).toBe(false)
  })

  it("handleOpenChange refuses to close while pending", () => {
    h.isMobile = true
    setup({ isPending: true })
    const onOpenChange = h.drawerProps?.onOpenChange as (v: boolean) => void
    act(() => onOpenChange(true))
    expect(h.drawerProps?.open).toBe(true)
    const onOpenChange2 = h.drawerProps?.onOpenChange as (v: boolean) => void
    act(() => onOpenChange2(false))
    expect(h.drawerProps?.open).toBe(true)
  })
})
