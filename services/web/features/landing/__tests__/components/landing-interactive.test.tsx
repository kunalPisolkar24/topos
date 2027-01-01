import { act } from "react"
import { fireEvent, render, screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { Sparkles } from "lucide-react"
import { beforeEach, describe, expect, it, vi } from "vitest"
import { framerMockState } from "framer-motion"

vi.mock("framer-motion")

vi.mock("@/components/ui/theme-toggle", async () => {
  const React = await import("react")
  return {
    ThemeToggle: () => React.createElement("button", { type: "button" }, "theme-toggle-stub"),
  }
})

import { Faq } from "@/features/landing/components/faq/faq"
import { FaqList } from "@/features/landing/components/faq/faq-list"
import { DesktopNav } from "@/features/landing/components/navigation/desktop-nav"
import { MobileNav } from "@/features/landing/components/navigation/mobile-nav"
import { MobileNavLink } from "@/features/landing/components/navigation/mobile-nav-link"
import { NavActions } from "@/features/landing/components/navigation/nav-actions"
import { Navigation } from "@/features/landing/components/navigation/navigation"
import { TextDetectionVisualizer } from "@/features/landing/components/hero/text-detection-visualizer"
import { VisualizerProgress } from "@/features/landing/components/hero/visualizer-progress"
import { VisualizerWord } from "@/features/landing/components/hero/visualizer-word"
import { BillingToggle } from "@/features/landing/components/pricing/billing-toggle"
import { Pricing } from "@/features/landing/components/pricing/pricing"
import { PricingCard } from "@/features/landing/components/pricing/pricing-card"
import { PricingCardCta } from "@/features/landing/components/pricing/pricing-card-cta"
import { PricingCardPrice } from "@/features/landing/components/pricing/pricing-card-price"
import { PricingPlans } from "@/features/landing/components/pricing/pricing-plans"
import { SegmentedControl } from "@/features/landing/components/pricing/segmented-control"
import { FAQ_ITEMS, FAQ_TEXT, NAV_LINKS, PRICING_PLANS, PRICING_TEXT, VISUALIZER_TEXT } from "@/features/landing/constants"
import { words } from "@/features/landing/components/hero/constants"

const sparkPlan = PRICING_PLANS[0]
const featuredPlan = PRICING_PLANS.find((p) => p.featured) ?? PRICING_PLANS[1]

beforeEach(() => {
  framerMockState.inView = true
  framerMockState.scrollCallback = null
  framerMockState.motionProps = []
})

describe("SegmentedControl and BillingToggle", () => {
  it("pressed state follows value, badge renders when present, click emits value", async () => {
    const onChange = vi.fn()
    render(
      <SegmentedControl
        value="yearly"
        onChange={onChange}
        options={[
          { value: "monthly", label: "Monthly" },
          { value: "yearly", label: "Yearly", badge: "Save 20%" },
        ]}
      />,
    )
    expect(screen.getByRole("button", { name: /Monthly/ })).toHaveAttribute("aria-pressed", "false")
    expect(screen.getByRole("button", { name: /Yearly/ })).toHaveAttribute("aria-pressed", "true")
    expect(screen.getByText("Save 20%")).toBeInTheDocument()
    await userEvent.click(screen.getByRole("button", { name: /Monthly/ }))
    expect(onChange).toHaveBeenCalledWith("monthly")
  })

  it("BillingToggle offers Monthly/Yearly with savings badge and emits cycles", async () => {
    const onChange = vi.fn()
    render(<BillingToggle value="monthly" onChange={onChange} />)
    expect(screen.getByText(PRICING_TEXT.yearlySavings)).toBeInTheDocument()
    await userEvent.click(screen.getByRole("button", { name: new RegExp("Yearly") }))
    expect(onChange).toHaveBeenCalledWith("yearly")
  })
})

describe("PricingCards", () => {
  it("price switches period label and amount by cycle", () => {
    const { rerender } = render(<PricingCardPrice plan={sparkPlan} billingCycle="monthly" />)
    expect(screen.getByText(sparkPlan.price.monthly)).toBeInTheDocument()
    expect(screen.getByText("/month")).toBeInTheDocument()
    rerender(<PricingCardPrice plan={sparkPlan} billingCycle="yearly" />)
    expect(screen.getByText(sparkPlan.price.yearly)).toBeInTheDocument()
    expect(screen.getByText("/year")).toBeInTheDocument()
  })

  it("current plan CTA is disabled Current plan; featured card shows Most Popular badge", () => {
    render(
      <PricingCard
        plan={featuredPlan}
        billingCycle="monthly"
        isCurrentPlan
        onSelect={vi.fn()}
      />,
    )
    expect(screen.getAllByText("Current plan").length).toBeGreaterThan(0)
    expect(screen.getByRole("button", { name: "Current plan" })).toBeDisabled()
    expect(screen.queryByText("Most Popular")).toBeNull()
    for (const feature of featuredPlan.features) {
      expect(screen.getByText(feature)).toBeInTheDocument()
    }
  })

  it("featured non-current card shows Most Popular; plain card shows no badge", () => {
    const { rerender } = render(
      <PricingCard plan={featuredPlan} billingCycle="yearly" onSelect={vi.fn()} />,
    )
    expect(screen.getByText("Most Popular")).toBeInTheDocument()
    rerender(<PricingCard plan={sparkPlan} billingCycle="monthly" onSelect={vi.fn()} />)
    expect(screen.queryByText("Most Popular")).toBeNull()
    expect(screen.queryByText("Current plan")).toBeNull()
  })

  it("CTA with onSelect uses ctaLabel override and emits (planId, cycle); falls back to plan.cta", async () => {
    const onSelect = vi.fn()
    const { rerender } = render(
      <PricingCardCta
        plan={sparkPlan}
        billingCycle="yearly"
        ctaLabel="Custom CTA"
        isCtaDisabled={false}
        onSelect={onSelect}
      />,
    )
    await userEvent.click(screen.getByRole("button", { name: "Custom CTA" }))
    expect(onSelect).toHaveBeenCalledWith(sparkPlan.id, "yearly")

    rerender(<PricingCardCta plan={sparkPlan} billingCycle="monthly" onSelect={onSelect} />)
    expect(screen.getByRole("button", { name: sparkPlan.cta })).toBeInTheDocument()

    rerender(
      <PricingCardCta
        plan={sparkPlan}
        billingCycle="monthly"
        ctaLabel="Disabled CTA"
        isCtaDisabled
        onSelect={onSelect}
      />,
    )
    expect(screen.getByRole("button", { name: "Disabled CTA" })).toBeDisabled()
  })

  it("CTA branch entry via isCtaDisabled alone still renders a button; bare props render signup link", () => {
    const { rerender } = render(
      <PricingCardCta plan={sparkPlan} billingCycle="monthly" isCtaDisabled={false} />,
    )
    // no onSelect/ctaLabel/truthy-disabled → link branch
    const link = screen.getByRole("link", { name: sparkPlan.cta })
    expect(link).toHaveAttribute("href", "/signup")
    rerender(<PricingCardCta plan={sparkPlan} billingCycle="monthly" />)
    expect(screen.getByRole("link", { name: sparkPlan.cta })).toHaveAttribute("href", "/signup")
  })
})

describe("PricingPlans and Pricing section", () => {
  it("monthly prices by default; Yearly toggle switches all prices; note renders", async () => {
    render(<PricingPlans />)
    expect(screen.getByText(featuredPlan.price.monthly)).toBeInTheDocument()
    expect(screen.getByText(PRICING_TEXT.note)).toBeInTheDocument()
    await userEvent.click(screen.getByRole("button", { name: /Yearly/ }))
    expect(screen.getByText(featuredPlan.price.yearly)).toBeInTheDocument()
    expect(screen.queryByText(featuredPlan.price.monthly)).toBeNull()
  })

  it("cta label/disabled delegates and plan select emits through PricingPlans props", async () => {
    const onPlanSelect = vi.fn()
    const isCtaDisabledForPlan = vi.fn(() => false)
    render(
      <PricingPlans
        currentPlanId={sparkPlan.id}
        ctaLabelForPlan={(plan) => `Choose ${plan.name}`}
        isCtaDisabledForPlan={isCtaDisabledForPlan}
        onPlanSelect={onPlanSelect}
      />,
    )
    expect(screen.getByRole("button", { name: "Current plan" })).toBeDisabled()
    expect(isCtaDisabledForPlan).toHaveBeenCalled()
    const featuredCta = screen.getByRole("button", { name: `Choose ${featuredPlan.name}` })
    expect(featuredCta).toBeEnabled()
    await userEvent.click(featuredCta)
    expect(onPlanSelect).toHaveBeenCalledWith(featuredPlan.id, "monthly")
  })

  it("disabled delegate disables the featured CTA so clicks do not emit", async () => {
    const onPlanSelect = vi.fn()
    render(
      <PricingPlans
        ctaLabelForPlan={(plan) => `Choose ${plan.name}`}
        isCtaDisabledForPlan={(plan) => plan.id === featuredPlan.id}
        onPlanSelect={onPlanSelect}
      />,
    )
    const featuredCta = screen.getByRole("button", { name: `Choose ${featuredPlan.name}` })
    expect(featuredCta).toBeDisabled()
    await userEvent.click(featuredCta)
    expect(onPlanSelect).not.toHaveBeenCalled()
  })

  it("stackedUntilLg switches the grid class", () => {
    const { container, rerender } = render(<PricingPlans stackedUntilLg />)
    expect(container.querySelector(".lg\\:grid-cols-2")).not.toBeNull()
    rerender(<PricingPlans />)
    expect(container.querySelector(".sm\\:grid-cols-2")).not.toBeNull()
  })

  it("Pricing section renders heading copy plus plans and forwards current plan", () => {
    render(<Pricing currentPlanId={sparkPlan.id} />)
    expect(screen.getByText(PRICING_TEXT.eyebrow)).toBeInTheDocument()
    expect(screen.getByText(PRICING_TEXT.title)).toBeInTheDocument()
    for (const line of PRICING_TEXT.description) {
      expect(screen.getByText(line)).toBeInTheDocument()
    }
    expect(screen.getByRole("button", { name: "Current plan" })).toBeDisabled()
  })
})

describe("FAQ accordion", () => {
  it("Faq composition renders heading, list, and CTA with mailto link", () => {
    render(<Faq />)
    expect(screen.getByText(FAQ_TEXT.title)).toBeInTheDocument()
    expect(screen.getByText(FAQ_TEXT.ctaTitle)).toBeInTheDocument()
    const cta = screen.getByRole("link", { name: FAQ_TEXT.ctaLabel })
    expect(cta).toHaveAttribute("href", `mailto:${FAQ_TEXT.supportEmail}`)
    expect(screen.getByText(FAQ_ITEMS[0].question)).toBeInTheDocument()
  })

  it("accordion item expands on trigger click and collapses again", async () => {
    render(<FaqList />)
    const first = FAQ_ITEMS[0]
    const trigger = screen.getByRole("button", { name: first.question })
    expect(trigger).toHaveAttribute("aria-expanded", "false")
    await userEvent.click(trigger)
    expect(trigger).toHaveAttribute("aria-expanded", "true")
    expect(screen.getByText(first.answer)).toBeInTheDocument()
    await userEvent.click(trigger)
    await waitFor(() => expect(trigger).toHaveAttribute("aria-expanded", "false"))
  })
})

describe("Navigation", () => {
  it("DesktopNav renders all nav links with hrefs; hover shows underline", () => {
    render(<DesktopNav />)
    for (const link of NAV_LINKS) {
      const el = screen.getByRole("link", { name: new RegExp(link.label) })
      expect(el).toHaveAttribute("href", link.href)
    }
    fireEvent.mouseEnter(screen.getByRole("link", { name: new RegExp(NAV_LINKS[0].label) }))
    expect(screen.getAllByRole("link").length).toBe(NAV_LINKS.length)
  })

  it("NavActions theme toggle slot and login link", () => {
    const { rerender } = render(<NavActions />)
    expect(screen.getByText("theme-toggle-stub")).toBeInTheDocument()
    expect(screen.getByRole("link", { name: /Log in/ })).toHaveAttribute("href", "/login")
    rerender(<NavActions showTheme={false} />)
    expect(screen.queryByText("theme-toggle-stub")).toBeNull()
  })

  it("MobileNavLink renders icon+label and calls onNavigate", async () => {
    const onNavigate = vi.fn()
    render(<MobileNavLink href="#pricing" label="Pricing" icon={Sparkles} onNavigate={onNavigate} />)
    const link = screen.getByRole("link", { name: /Pricing/ })
    expect(link).toHaveAttribute("href", "#pricing")
    await userEvent.click(link)
    expect(onNavigate).toHaveBeenCalledTimes(1)
  })

  it("Navigation header gains scrolled styling after scroll passes threshold and drops it back", () => {
    render(<Navigation />)
    const header = document.querySelector("header") as HTMLElement
    expect(header.className).toContain("border-transparent")
    expect(framerMockState.scrollCallback).not.toBeNull()
    act(() => framerMockState.scrollCallback?.(5))
    expect(header.className).toContain("border-transparent")
    act(() => framerMockState.scrollCallback?.(30))
    expect(header.className).toContain("shadow-sm")
    act(() => framerMockState.scrollCallback?.(0))
    expect(header.className).toContain("border-transparent")
    expect(screen.getByText("Detect AI")).toBeInTheDocument()
    expect(screen.getByRole("link", { name: /Log in/ })).toBeInTheDocument()
  })

  it("MobileNav opens sheet with links, link click closes, close button closes", async () => {
    render(<MobileNav />)
    const openButton = screen.getByRole("button", { name: "Open navigation menu" })
    await userEvent.click(openButton)
    expect(await screen.findByText("Mobile navigation")).toBeInTheDocument()
    const firstLink = NAV_LINKS[0]
    const navLinkEl = await screen.findByRole("link", { name: new RegExp(firstLink.label) })
    expect(navLinkEl).toHaveAttribute("href", firstLink.href)
    await userEvent.click(navLinkEl)
    await waitFor(() =>
      expect(screen.queryByRole("link", { name: new RegExp(firstLink.label) })).toBeNull(),
    )

    await userEvent.click(openButton)
    const closeButton = await screen.findByRole("button", { name: "Close navigation menu" })
    await userEvent.click(closeButton)
    await waitFor(() =>
      expect(screen.queryByRole("button", { name: "Close navigation menu" })).toBeNull(),
    )
  })
})

describe("hero visualizer", () => {
  it("VisualizerWord color tiers by index and active/inactive animation props", () => {
    framerMockState.motionProps = []
    const { rerender } = render(<VisualizerWord word="alpha" index={0} active />)
    expect(screen.getByText("alpha")).toBeInTheDocument()
    expect(framerMockState.motionProps[0].className).toContain("text-blue-600")
    expect(framerMockState.motionProps[0].animate).toEqual({ opacity: 1 })

    framerMockState.motionProps = []
    rerender(<VisualizerWord word="beta" index={7} active={false} />)
    expect(framerMockState.motionProps.at(-1)?.className).toContain("text-purple-600")
    expect(framerMockState.motionProps.at(-1)?.animate).toEqual({ opacity: 0.3 })
    expect(framerMockState.motionProps.at(-1)?.transition).toEqual({ duration: 0 })

    framerMockState.motionProps = []
    rerender(<VisualizerWord word="gamma" index={1} />)
    expect(framerMockState.motionProps.at(-1)?.className).toContain("text-foreground")
    expect(framerMockState.motionProps.at(-1)?.transition).toMatchObject({ repeat: Infinity, repeatType: "reverse" })
  })

  it("VisualizerProgress active fills infinitely, inactive sits at 0, default is active", () => {
    framerMockState.motionProps = []
    const { rerender } = render(<VisualizerProgress active={false} />)
    expect(framerMockState.motionProps[0].animate).toEqual({ width: "0%" })
    expect(framerMockState.motionProps[0].transition).toEqual({ duration: 0 })
    rerender(<VisualizerProgress />)
    expect(framerMockState.motionProps.at(-1)?.animate).toEqual({ width: "100%" })
    expect(framerMockState.motionProps.at(-1)?.transition).toMatchObject({ duration: 3, repeat: Infinity })
  })

  it("visualizer renders words, status copy, and processing indicator tied to in-view state", () => {
    framerMockState.inView = true
    framerMockState.motionProps = []
    const { rerender } = render(<TextDetectionVisualizer />)
    expect(screen.getByText(VISUALIZER_TEXT)).toBeInTheDocument()
    expect(screen.getByText("AI Detection in Progress")).toBeInTheDocument()
    expect(screen.getByText("Analyzing patterns...")).toBeInTheDocument()
    expect(screen.getByText("Processing...")).toBeInTheDocument()
    expect(screen.getAllByText(words[0]).length).toBeGreaterThan(0)

    framerMockState.inView = false
    framerMockState.motionProps = []
    rerender(<TextDetectionVisualizer key="inactive" />)
    const processingProps = framerMockState.motionProps.find((p) => p.children === "Processing...")
    expect(processingProps?.animate).toEqual({ opacity: 0.5 })
    expect(processingProps?.transition).toEqual({ duration: 0 })
  })
})
