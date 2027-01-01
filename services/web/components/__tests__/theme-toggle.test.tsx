import { render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { beforeEach, describe, expect, it, vi } from "vitest"

const h = vi.hoisted(() => ({
  resolvedTheme: undefined as string | undefined,
  setTheme: vi.fn(),
  togglerProps: null as Record<string, unknown> | null,
}))

vi.mock("next-themes", () => ({
  useTheme: () => ({ resolvedTheme: h.resolvedTheme, setTheme: h.setTheme }),
}))

vi.mock("@/components/ui/animated-theme-toggler", async () => {
  const React = await import("react")
  return {
    AnimatedThemeToggler: (props: Record<string, unknown>) => {
      h.togglerProps = props
      const { onThemeChange, ...rest } = props as {
        onThemeChange?: (t: "light" | "dark") => void
        [key: string]: unknown
      }
      return React.createElement(
        "button",
        {
          ...rest,
          onClick: () => onThemeChange?.("dark"),
        },
        "toggler",
      )
    },
  }
})

import { ThemeToggle } from "@/components/ui/theme-toggle"

beforeEach(() => {
  h.togglerProps = null
  h.setTheme.mockClear()
})

describe("ThemeToggle", () => {
  it("derives dark theme and wires onThemeChange to setTheme", async () => {
    h.resolvedTheme = "dark"
    render(<ThemeToggle />)
    const button = screen.getByRole("button", { name: "Toggle theme" })
    expect(button).toBeInTheDocument()
    expect(h.togglerProps?.theme).toBe("dark")
    expect(h.togglerProps?.onThemeChange).toBe(h.setTheme)
    expect(String(h.togglerProps?.className)).toContain("rounded-full")
    await userEvent.click(button)
    expect(h.setTheme).toHaveBeenCalledWith("dark")
  })

  it("derives light theme when resolvedTheme is light or undefined", () => {
    h.resolvedTheme = "light"
    render(<ThemeToggle />)
    expect(h.togglerProps?.theme).toBe("light")
  })

  it("derives light theme when resolvedTheme is undefined", () => {
    h.resolvedTheme = undefined
    render(<ThemeToggle />)
    expect(h.togglerProps?.theme).toBe("light")
  })
})
