import { render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { describe, expect, it, vi } from "vitest"

const hooks = vi.hoisted(() => ({
  useMessageScroller: vi.fn(() => ({ scrollToEnd: vi.fn() })),
  useMessageScrollerScrollable: vi.fn(() => true),
  useMessageScrollerVisibility: vi.fn(() => true),
}))

vi.mock("@shadcn/react/message-scroller", async () => {
  const React = await import("react")
  const make = (slot: string) => {
    function Wrapper({ children, className, ...props }: Record<string, unknown>) {
      const domProps: Record<string, unknown> = {}
      for (const [k, v] of Object.entries(props as Record<string, unknown>)) {
        if (!["direction", "render"].includes(k)) domProps[k] = v
      }
      return React.createElement(
        "div",
        { "data-slot": slot, className, ...domProps },
        children as React.ReactNode,
      )
    }
    Wrapper.displayName = `Wrapper(${slot})`
    return Wrapper
  }
  return {
    MessageScroller: {
      Provider: make("provider"),
      Root: make("message-scroller"),
      Viewport: make("message-scroller-viewport"),
      Content: make("message-scroller-content"),
      Item: make("message-scroller-item"),
      Button: ({ children, ...props }: Record<string, unknown>) => {
        const domProps: Record<string, unknown> = {}
        for (const [k, v] of Object.entries(props as Record<string, unknown>)) {
          if (!["direction", "render"].includes(k)) domProps[k] = v
        }
        return React.createElement(
          "button",
          { "data-slot": "message-scroller-button", ...domProps },
          children as React.ReactNode,
        )
      },
    },
    useMessageScroller: hooks.useMessageScroller,
    useMessageScrollerScrollable: hooks.useMessageScrollerScrollable,
    useMessageScrollerVisibility: hooks.useMessageScrollerVisibility,
  }
})

import {
  MessageScroller,
  MessageScrollerButton,
  MessageScrollerContent,
  MessageScrollerItem,
  MessageScrollerProvider,
  MessageScrollerViewport,
  useMessageScroller,
  useMessageScrollerScrollable,
  useMessageScrollerVisibility,
} from "@/components/ui/message-scroller"

describe("message-scroller wrappers", () => {
  it("renders provider/root/viewport/content/item with slots and merged classes", () => {
    render(
      <MessageScrollerProvider>
        <MessageScroller className="m-2">
          <MessageScrollerViewport className="m-8">
            <MessageScrollerContent className="m-4">
              <MessageScrollerItem className="m-4">msg-1</MessageScrollerItem>
              <MessageScrollerItem scrollAnchor>anchor</MessageScrollerItem>
            </MessageScrollerContent>
          </MessageScrollerViewport>
        </MessageScroller>
      </MessageScrollerProvider>,
    )
    expect(screen.getByText("msg-1")).toBeInTheDocument()
    expect(screen.getByText("anchor")).toBeInTheDocument()
    const root = document.querySelector('[data-slot="message-scroller"]')
    expect(root?.className).toContain("m-2")
    expect(root?.className).toContain("group/message-scroller")
    expect(document.querySelector('[data-slot="message-scroller-viewport"]')?.className).toContain("m-8")
    // Item default scrollAnchor=false still renders; anchored item carries scrollAnchor attr via primitive passthrough
    const items = document.querySelectorAll('[data-slot="message-scroller-item"]')
    expect(items).toHaveLength(2)
  })

  it("scroll-to-end button shows default content and handles clicks", async () => {
    const onClick = vi.fn()
    render(<MessageScrollerButton onClick={onClick} />)
    const button = screen.getByRole("button", { name: "Scroll to end" })
    expect(button).toHaveAttribute("data-direction", "end")
    await userEvent.click(button)
    expect(onClick).toHaveBeenCalledTimes(1)
  })

  it("start-direction button label and custom children/variant/size", async () => {
    const onClick = vi.fn()
    render(
      <MessageScrollerButton direction="start" variant="outline" size="lg" onClick={onClick}>
        custom-label
      </MessageScrollerButton>,
    )
    const button = screen.getByRole("button", { name: "custom-label" })
    expect(button).toHaveAttribute("data-direction", "start")
    expect(button).toHaveAttribute("data-variant", "outline")
    expect(button).toHaveAttribute("data-size", "lg")
    await userEvent.click(button)
    expect(onClick).toHaveBeenCalledTimes(1)
  })

  it("start direction default content says Scroll to start", () => {
    render(<MessageScrollerButton direction="start" />)
    expect(screen.getByRole("button", { name: "Scroll to start" })).toBeInTheDocument()
  })

  it("re-exports the primitive hooks unchanged", () => {
    expect(useMessageScroller).toBe(hooks.useMessageScroller)
    expect(useMessageScrollerScrollable).toBe(hooks.useMessageScrollerScrollable)
    expect(useMessageScrollerVisibility).toBe(hooks.useMessageScrollerVisibility)
  })
})
