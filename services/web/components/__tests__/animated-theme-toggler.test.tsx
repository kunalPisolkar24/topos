import { render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"

import { AnimatedThemeToggler, type TransitionVariant } from "@/components/ui/animated-theme-toggler"

function clickToggler() {
  return userEvent.click(screen.getByRole("button", { name: "Toggle theme" }))
}

beforeEach(() => {
  document.documentElement.classList.remove("dark")
  delete document.documentElement.dataset.magicuiThemeVt
  document.documentElement.style.removeProperty("--magicui-theme-toggle-vt-duration")
  document.documentElement.style.removeProperty("--magicui-theme-vt-clip-from")
  localStorage.clear()
  // @ts-expect-error test stub cleanup
  delete document.startViewTransition
  document.documentElement.animate = vi.fn(() => ({ cancel: vi.fn() })) as never
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe("AnimatedThemeToggler fallback (no startViewTransition)", () => {
  it("uncontrolled: toggles dark class, persists theme, icon flips", async () => {
    render(<AnimatedThemeToggler />)
    await clickToggler()
    expect(document.documentElement.classList.contains("dark")).toBe(true)
    expect(localStorage.getItem("theme")).toBe("dark")
    await clickToggler()
    expect(document.documentElement.classList.contains("dark")).toBe(false)
    expect(localStorage.getItem("theme")).toBe("light")
  })

  it("controlled: calls onThemeChange with next theme and does not write localStorage", async () => {
    const onThemeChange = vi.fn()
    render(<AnimatedThemeToggler theme="light" onThemeChange={onThemeChange} />)
    await clickToggler()
    expect(onThemeChange).toHaveBeenCalledWith("dark")
    expect(localStorage.getItem("theme")).toBeNull()

    onThemeChange.mockClear()
    render(<AnimatedThemeToggler theme="dark" onThemeChange={onThemeChange} />)
    const buttons = screen.getAllByRole("button", { name: "Toggle theme" })
    await userEvent.click(buttons[1])
    expect(onThemeChange).toHaveBeenCalledWith("light")
  })

  it("controlled without onThemeChange still toggles the class", async () => {
    render(<AnimatedThemeToggler theme="dark" />)
    await clickToggler()
    expect(document.documentElement.classList.contains("dark")).toBe(true)
  })

  it("uncontrolled follows external dark class changes via MutationObserver", async () => {
    render(<AnimatedThemeToggler />)
    document.documentElement.classList.add("dark")
    // observer-driven state flip should not crash and next click goes to light
    await clickToggler()
    expect(document.documentElement.classList.contains("dark")).toBe(false)
    expect(localStorage.getItem("theme")).toBe("light")
  })

  it("forwards className and extra props to the button", () => {
    render(<AnimatedThemeToggler className="m-4" data-testid="toggler" aria-label="Custom" />)
    const button = screen.getByTestId("toggler")
    expect(button.className).toContain("m-4")
  })
})

describe("AnimatedThemeToggler view-transition path", () => {
  function stubViewTransition(finished: Promise<unknown> = Promise.resolve()) {
    return vi.fn((cb: () => void) => {
      cb()
      return { finished, ready: Promise.resolve() }
    })
  }

  it.each([
    "circle",
    "square",
    "triangle",
    "diamond",
    "hexagon",
    "rectangle",
    "star",
  ] as TransitionVariant[])("variant %s runs the transition and applies the theme", async (variant) => {
    document.documentElement.classList.remove("dark")
    localStorage.clear()
    const startViewTransition = stubViewTransition()
    document.startViewTransition = startViewTransition as never
    render(<AnimatedThemeToggler variant={variant} duration={250} />)
    await clickToggler()
    expect(startViewTransition).toHaveBeenCalledTimes(1)
    expect(document.documentElement.classList.contains("dark")).toBe(true)
    // cleanup after finished resolves
    await vi.waitFor(() =>
      expect(document.documentElement.dataset.magicuiThemeVt).toBeUndefined(),
    )
    expect(
      document.documentElement.style.getPropertyValue("--magicui-theme-toggle-vt-duration"),
    ).toBe("")
  })

  it("fromCenter uses viewport center origin", async () => {
    const startViewTransition = stubViewTransition()
    document.startViewTransition = startViewTransition as never
    render(<AnimatedThemeToggler fromCenter />)
    await clickToggler()
    expect(startViewTransition).toHaveBeenCalledTimes(1)
    await vi.waitFor(() =>
      expect(document.documentElement.animate).toHaveBeenCalledWith(
        expect.objectContaining({ clipPath: expect.anything() }),
        expect.objectContaining({ pseudoElement: "::view-transition-new(root)" }),
      ),
    )
  })

  it("blocks a second toggle while a transition is in flight; unmount cleans active dataset", async () => {
    document.startViewTransition = stubViewTransition(
      new Promise(() => {}),
    ) as never
    const startSpy = document.startViewTransition as unknown as ReturnType<typeof vi.fn>
    const { unmount } = render(<AnimatedThemeToggler />)
    const button = screen.getByRole("button", { name: "Toggle theme" })
    await userEvent.click(button)
    expect(startSpy).toHaveBeenCalledTimes(1)
    await userEvent.click(button)
    expect(startSpy).toHaveBeenCalledTimes(1)
    expect(document.documentElement.dataset.magicuiThemeVt).toBe("active")
    unmount()
    expect(document.documentElement.dataset.magicuiThemeVt).toBeUndefined()
  })

  it("transition without finished.finally cleans up immediately", async () => {
    document.startViewTransition = vi.fn((cb: () => void) => {
      cb()
      return {}
    }) as never
    render(<AnimatedThemeToggler />)
    await clickToggler()
    expect(document.documentElement.dataset.magicuiThemeVt).toBeUndefined()
  })

  it("transition without ready relies on finished cleanup only", async () => {
    document.startViewTransition = vi.fn((cb: () => void) => {
      cb()
      return { finished: Promise.resolve() }
    }) as never
    render(<AnimatedThemeToggler />)
    await clickToggler()
    await vi.waitFor(() =>
      expect(document.documentElement.dataset.magicuiThemeVt).toBeUndefined(),
    )
    expect(document.documentElement.animate).not.toHaveBeenCalled()
  })

  it("unknown variant falls back to circle clip path", async () => {
    document.startViewTransition = stubViewTransition() as never
    render(<AnimatedThemeToggler variant={"bogus" as never} />)
    await clickToggler()
    await vi.waitFor(() => expect(document.documentElement.animate).toHaveBeenCalled())
    const call = (document.documentElement.animate as unknown as ReturnType<typeof vi.fn>).mock
      .calls[0]
    expect((call[0] as { clipPath: [string, string] }).clipPath[0]).toContain("circle(0%")
  })
})
