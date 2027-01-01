import { createRef } from "react"
import { render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { describe, expect, it } from "vitest"

import { PasswordInput } from "@/components/ui/password-input"

describe("PasswordInput", () => {
  it("starts as password type and toggles to text with eye icons", async () => {
    render(<PasswordInput placeholder="Password" />)
    const input = screen.getByPlaceholderText("Password")
    expect(input).toHaveAttribute("type", "password")
    const toggle = screen.getByRole("button", { name: "Show password" })
    await userEvent.click(toggle)
    expect(input).toHaveAttribute("type", "text")
    expect(screen.getByRole("button", { name: "Hide password" })).toBeInTheDocument()
    await userEvent.click(screen.getByRole("button", { name: "Hide password" }))
    expect(input).toHaveAttribute("type", "password")
  })

  it("disabled suppresses both the input and the toggle", async () => {
    render(<PasswordInput placeholder="Pw" disabled />)
    const input = screen.getByPlaceholderText("Pw")
    expect(input).toBeDisabled()
    const toggle = screen.getByRole("button", { name: "Show password" })
    expect(toggle).toBeDisabled()
    await userEvent.click(toggle)
    expect(input).toHaveAttribute("type", "password")
  })

  it("forwards ref to the underlying input and merges className", () => {
    const ref = createRef<HTMLInputElement>()
    render(<PasswordInput ref={ref} placeholder="RefPw" className="m-4" />)
    const input = screen.getByPlaceholderText("RefPw")
    expect(ref.current).toBe(input)
    expect(input.className).toContain("m-4")
    expect(input.className).toContain("pr-9")
  })
})
