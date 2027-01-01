import { render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { beforeEach, describe, expect, it, vi } from "vitest"

const h = vi.hoisted(() => ({
  activeSection: "profile" as string,
  onSectionChange: vi.fn(),
}))

vi.mock("@/features/settings/hooks/layout/use-settings-view", () => ({
  useSettingsView: () => ({ activeSection: h.activeSection, onSectionChange: h.onSectionChange }),
}))

vi.mock("@/features/settings/components/profile/profile-section", async () => {
  const React = await import("react")
  return {
    ProfileSection: () => React.createElement("div", { "data-testid": "section-profile" }, "profile"),
  }
})
vi.mock("@/features/settings/components/account/account-section", async () => {
  const React = await import("react")
  return {
    AccountSection: () => React.createElement("div", { "data-testid": "section-account" }, "account"),
  }
})
vi.mock("@/features/settings/components/billing/billing-section", async () => {
  const React = await import("react")
  return {
    BillingSection: () => React.createElement("div", { "data-testid": "section-billing" }, "billing"),
  }
})

import { SettingsView } from "@/features/settings/components/layout/settings-view"

beforeEach(() => {
  h.activeSection = "profile"
  h.onSectionChange.mockClear()
})

describe("SettingsView", () => {
  it("renders the profile section for the profile tab and both nav orientations", () => {
    render(<SettingsView />)
    expect(screen.getByTestId("section-profile")).toBeInTheDocument()
    expect(screen.getByRole("heading", { name: "Settings" })).toBeInTheDocument()
    const profileButtons = screen.getAllByRole("button", { name: /Profile/ })
    expect(profileButtons).toHaveLength(2)
    expect(profileButtons[0]).toHaveAttribute("aria-current", "page")
  })

  it("renders account and billing sections for their tabs", () => {
    h.activeSection = "account"
    const { rerender } = render(<SettingsView />)
    expect(screen.getByTestId("section-account")).toBeInTheDocument()
    h.activeSection = "billing"
    rerender(<SettingsView />)
    expect(screen.getByTestId("section-billing")).toBeInTheDocument()
    expect(screen.queryByTestId("section-profile")).toBeNull()
  })

  it("nav clicks call onSectionChange with the section id", async () => {
    render(<SettingsView />)
    const billingButtons = screen.getAllByRole("button", { name: /Billing/ })
    await userEvent.click(billingButtons[0])
    expect(h.onSectionChange).toHaveBeenCalledWith("billing")
  })
})
