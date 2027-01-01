import { render, screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { describe, expect, it } from "vitest"

import {
  Toaster,
  Toast,
  ToastAction,
  ToastClose,
  ToastContent,
  ToastDescription,
  ToastPortal,
  ToastProvider,
  ToastTitle,
  ToastViewport,
  createToastManager,
  toast,
  useToastManager,
} from "@/components/ui/toast"

function Probe() {
  const manager = useToastManager()
  return (
    <div>
      <button
        onClick={() =>
          manager.add({ title: "added-title", description: "added-desc", type: "success" })
        }
      >
        add-success
      </button>
      <button
        onClick={() => manager.add({ title: "info-title", type: "info" })}
      >
        add-info
      </button>
      <button
        onClick={() => manager.add({ title: "warn-title", type: "warning" })}
      >
        add-warning
      </button>
      <button
        onClick={() => manager.add({ title: "err-title", type: "error" })}
      >
        add-error
      </button>
      <button
        onClick={() => manager.add({ title: "load-title", type: "loading" })}
      >
        add-loading
      </button>
      <button
        onClick={() => manager.add({ title: "plain-title" })}
      >
        add-plain
      </button>
    </div>
  )
}

describe("toast wrappers", () => {
  it("manager add renders toasts of each type through Toaster/ToastList icons", async () => {
    render(
      <Toaster>
        <Probe />
      </Toaster>,
    )
    for (const [button, title] of [
      ["add-success", "added-title"],
      ["add-info", "info-title"],
      ["add-warning", "warn-title"],
      ["add-error", "err-title"],
      ["add-loading", "load-title"],
      ["add-plain", "plain-title"],
    ] as const) {
      await userEvent.click(screen.getByRole("button", { name: button }))
      expect(await screen.findByText(title)).toBeInTheDocument()
    }
    expect(screen.getByText("added-desc")).toBeInTheDocument()
    const icons = document.querySelectorAll('[data-slot="toast-icon"]')
    // success/info/warning/error/loading render icons; plain (no type) renders none
    expect(icons.length).toBeGreaterThanOrEqual(5)
  })

  it("toast.promise transforms loading to success on resolve", async () => {
    render(
      <Toaster>
        <Probe />
      </Toaster>,
    )
    let resolvePromise!: (v: string) => void
    const pending = new Promise<string>((res) => {
      resolvePromise = res
    })
    const tracked = toast.promise(pending, {
      loading: { title: "promise-loading" },
      success: { title: "promise-success" },
      error: { title: "promise-error" },
    })
    expect(await screen.findByText("promise-loading")).toBeInTheDocument()
    resolvePromise("done")
    await expect(tracked).resolves.toBe("done")
    expect(await screen.findByText("promise-success")).toBeInTheDocument()
    await waitFor(() => expect(screen.queryByText("promise-loading")).not.toBeInTheDocument())
  })

  it("toast.promise transforms loading to error on reject", async () => {
    render(
      <Toaster>
        <Probe />
      </Toaster>,
    )
    const failure = new Error("promise failed")
    const tracked = toast.promise(Promise.reject(failure), {
      loading: { title: "p2-loading" },
      success: { title: "p2-success" },
      error: { title: "p2-error" },
    })
    await expect(tracked).rejects.toBe(failure)
    expect(await screen.findByText("p2-error")).toBeInTheDocument()
  })

  it("standalone wrappers render with slots, close/action defaults, and custom children", async () => {
    const manager = createToastManager()
    render(
      <ToastProvider toastManager={manager}>
        <ToastPortal>
          <ToastViewport>
            <Toast toast={{ id: "standalone-1", title: "standalone-title" } as never}>
              <ToastContent>
                <div className="flex min-w-0 flex-1 flex-col gap-1">
                  <ToastTitle>standalone-title-text</ToastTitle>
                  <ToastDescription>standalone-desc</ToastDescription>
                </div>
                <ToastAction>Undo</ToastAction>
                <ToastClose />
              </ToastContent>
            </Toast>
            <Toast toast={{ id: "standalone-2", title: "second" } as never}>
              <ToastContent>
                <ToastClose>Dismiss</ToastClose>
              </ToastContent>
            </Toast>
          </ToastViewport>
        </ToastPortal>
      </ToastProvider>,
    )
    expect(await screen.findByText("standalone-title-text")).toBeInTheDocument()
    expect(screen.getByText("standalone-desc")).toBeInTheDocument()
    expect(screen.getByRole("button", { name: "Undo" })).toBeInTheDocument()
    const closeButtons = document.querySelectorAll('[data-slot="toast-close"]')
    expect(closeButtons.length).toBeGreaterThanOrEqual(1)
    expect(closeButtons[0].getAttribute("aria-label")).toBe("Close toast")
    expect(screen.getByText("Dismiss")).toBeInTheDocument()
    expect(document.querySelector('[data-slot="toast-portal"]')).not.toBeNull()
    expect(document.querySelector('[data-slot="toast-viewport"]')).not.toBeNull()
  })
})
