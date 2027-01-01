import { render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { beforeEach, describe, expect, it, vi } from "vitest"

const h = vi.hoisted(() => ({
  view: {
    usage: null as { premium: boolean } | null,
    isPending: false,
    error: null as Error | null,
    onRetry: vi.fn(),
    onBack: vi.fn(),
    openCheckout: vi.fn(async () => undefined),
    ctaStateForPlan: vi.fn((plan: { id: string }) => ({
      label: `cta-${plan.id}`,
      disabled: plan.id === "spark",
    })),
    showComingSoonNote: false,
  },
  pricingProps: null as Record<string, unknown> | null,
}))

vi.mock("@/features/upgrade/hooks/use-upgrade-view", () => ({
  useUpgradeView: () => h.view,
}))

vi.mock("@/features/landing/components/pricing", async () => {
  const React = await import("react")
  return {
    PricingPlans: (props: Record<string, unknown>) => {
      h.pricingProps = props
      return React.createElement("div", { "data-testid": "pricing-plans" }, "plans")
    },
  }
})

import { ComingSoonNote } from "@/features/upgrade/components/coming-soon-note"
import { UpgradeErrorState } from "@/features/upgrade/components/upgrade-error-state"
import { UpgradeHeader } from "@/features/upgrade/components/upgrade-header"
import { UpgradeLoadingState } from "@/features/upgrade/components/upgrade-loading-state"
import { UpgradeShell } from "@/features/upgrade/components/upgrade-shell"
import { UpgradeView } from "@/features/upgrade/components/upgrade-view"
import { UPGRADE_TEXT } from "@/features/upgrade/constants"

beforeEach(() => {
  h.view.usage = null
  h.view.isPending = false
  h.view.error = null
  h.view.showComingSoonNote = false
  h.view.onRetry.mockClear()
  h.view.onBack.mockClear()
  h.view.openCheckout.mockClear()
  h.view.ctaStateForPlan.mockClear()
  h.pricingProps = null
})

describe("upgrade presentational pieces", () => {
  it("ComingSoonNote, Header, Shell, ErrorState render and wire handlers", async () => {
    const onBack = vi.fn()
    const onRetry = vi.fn()
    render(
      <UpgradeShell>
        <UpgradeHeader onBack={onBack} />
        <ComingSoonNote />
      </UpgradeShell>,
    )
    expect(screen.getByText(UPGRADE_TEXT.comingSoonNote)).toBeInTheDocument()
    await userEvent.click(screen.getByRole("button", { name: new RegExp(UPGRADE_TEXT.backLabel) }))
    expect(onBack).toHaveBeenCalledTimes(1)

    render(<UpgradeErrorState onRetry={onRetry} />)
    expect(screen.getByText(UPGRADE_TEXT.error)).toBeInTheDocument()
    await userEvent.click(screen.getByRole("button", { name: UPGRADE_TEXT.retry }))
    expect(onRetry).toHaveBeenCalledTimes(1)
  })

  it("UpgradeLoadingState announces loading and renders plan skeletons", () => {
    render(<UpgradeLoadingState />)
    expect(screen.getByRole("status")).toHaveTextContent(UPGRADE_TEXT.loading)
    expect(document.querySelectorAll('[data-slot="skeleton"]').length).toBeGreaterThan(5)
  })
})

describe("UpgradeView states", () => {
  it("pending renders loading state only", () => {
    h.view.isPending = true
    render(<UpgradeView />)
    expect(screen.getByRole("status")).toHaveTextContent(UPGRADE_TEXT.loading)
    expect(screen.queryByTestId("pricing-plans")).toBeNull()
  })

  it("error renders error state with retry wired to onRetry", async () => {
    h.view.error = new Error("boom")
    render(<UpgradeView />)
    await userEvent.click(screen.getByRole("button", { name: UPGRADE_TEXT.retry }))
    expect(h.view.onRetry).toHaveBeenCalledTimes(1)
  })

  it("missing usage without error also renders error state", () => {
    h.view.usage = null
    render(<UpgradeView />)
    expect(screen.getByText(UPGRADE_TEXT.error)).toBeInTheDocument()
  })

  it("premium usage renders nothing", () => {
    h.view.usage = { premium: true }
    const { container } = render(<UpgradeView />)
    expect(container).toBeEmptyDOMElement()
  })

  it("normal state mounts pricing with spark current plan, cta delegation, checkout, and coming-soon toggle", async () => {
    h.view.usage = { premium: false }
    h.view.showComingSoonNote = true
    render(<UpgradeView />)
    expect(screen.getByTestId("pricing-plans")).toBeInTheDocument()
    expect(screen.getByText(UPGRADE_TEXT.comingSoonNote)).toBeInTheDocument()

    const props = h.pricingProps as {
      stackedUntilLg?: boolean
      currentPlanId?: string
      ctaLabelForPlan: (p: never) => string
      isCtaDisabledForPlan: (p: never) => boolean
      onPlanSelect: (id: string, cycle: string) => void
    }
    expect(props.stackedUntilLg).toBe(true)
    expect(props.currentPlanId).toBe("spark")
    expect(props.ctaLabelForPlan({ id: "pro" } as never)).toBe("cta-pro")
    expect(props.isCtaDisabledForPlan({ id: "spark" } as never)).toBe(true)
    props.onPlanSelect("pro", "yearly")
    expect(h.view.openCheckout).toHaveBeenCalledWith("pro", "yearly")

    await userEvent.click(screen.getByRole("button", { name: new RegExp(UPGRADE_TEXT.backLabel) }))
    expect(h.view.onBack).toHaveBeenCalledTimes(1)
  })

  it("normal state without coming-soon flag hides the note", () => {
    h.view.usage = { premium: false }
    h.view.showComingSoonNote = false
    render(<UpgradeView />)
    expect(screen.queryByText(UPGRADE_TEXT.comingSoonNote)).toBeNull()
  })
})
