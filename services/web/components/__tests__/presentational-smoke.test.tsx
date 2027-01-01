import { InfoIcon } from "@hugeicons/core-free-icons"
import { fireEvent, render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { Star } from "lucide-react"
import { describe, expect, it, vi } from "vitest"

vi.mock("framer-motion")

import { BrandLogo } from "@/components/ui/brand-logo"
import { BulletList } from "@/components/ui/bullet-list"
import { DetailCard } from "@/components/ui/detail-card"
import { ErrorPill } from "@/components/ui/error-pill"
import { GlassPanel } from "@/components/ui/glass-panel"
import { GradientDivider } from "@/components/ui/gradient-divider"
import { GradientPill } from "@/components/ui/gradient-pill"
import { GradientText } from "@/components/ui/gradient-text"
import { IconLink } from "@/components/ui/icon-link"
import { IconTile } from "@/components/ui/icon-tile"
import { Marquee } from "@/components/ui/marquee"
import { NavLink } from "@/components/ui/nav-link"
import { SectionHeading } from "@/components/ui/section-heading"
import { Skeleton } from "@/components/ui/skeleton"
import { Spinner } from "@/components/ui/spinner"
import { StatusDot } from "@/components/ui/status-dot"
import { TextLink } from "@/components/ui/text-link"

describe("presentational customs smoke", () => {
  it("ErrorPill renders message and retry wiring incl. retrying state", async () => {
    const onRetry = vi.fn()
    const { rerender } = render(<ErrorPill>Boom happened</ErrorPill>)
    expect(screen.getByRole("alert")).toHaveTextContent("Boom happened")
    expect(screen.queryByRole("button")).toBeNull()

    rerender(
      <ErrorPill onRetry={onRetry} retryLabel="Retry now">
        Failed again
      </ErrorPill>,
    )
    await userEvent.click(screen.getByRole("button", { name: "Retry now" }))
    expect(onRetry).toHaveBeenCalledTimes(1)

    rerender(
      <ErrorPill onRetry={onRetry} isRetrying>
        Retrying message
      </ErrorPill>,
    )
    expect(screen.getByRole("button", { name: "Retrying..." })).toBeDisabled()
  })

  it("IconTile tones/sizes/bordered/children", () => {
    const { rerender } = render(<IconTile icon={Star} />)
    rerender(<IconTile icon={Star} tone="muted" size="sm" bordered>x</IconTile>)
    expect(screen.getByText("x")).toBeInTheDocument()
    rerender(<IconTile icon={Star} tone="purple" size="md" bordered />)
    expect(screen.queryByText("x")).toBeNull()
  })

  it("IconLink lucide, hugeicon, external, and empty icon", () => {
    const { rerender } = render(<IconLink href="/a" icon={Star} label="A-link" />)
    expect(screen.getByRole("link", { name: "A-link" })).toHaveAttribute("href", "/a")
    rerender(<IconLink href="https://x.example" hugeIcon={InfoIcon} label="X-link" external />)
    const ext = screen.getByRole("link", { name: "X-link" })
    expect(ext).toHaveAttribute("target", "_blank")
    expect(ext).toHaveAttribute("rel", "noopener noreferrer")
    rerender(<IconLink href="/b" label="B-link" />)
    expect(screen.getByRole("link", { name: "B-link" })).toBeInTheDocument()
  })

  it("NavLink active underline, hover underline, callbacks, icon", async () => {
    const onMouseEnter = vi.fn()
    const onMouseLeave = vi.fn()
    const { rerender } = render(
      <NavLink href="/pricing" label="Pricing" icon={Star} onMouseEnter={onMouseEnter} onMouseLeave={onMouseLeave} />,
    )
    const link = screen.getByRole("link", { name: /Pricing/ })
    expect(link).toHaveAttribute("href", "/pricing")
    fireEvent.mouseEnter(link)
    expect(onMouseEnter).toHaveBeenCalled()
    fireEvent.mouseLeave(link)
    expect(onMouseLeave).toHaveBeenCalled()
    rerender(<NavLink href="/pricing" label="Pricing" active />)
    expect(screen.getByRole("link", { name: "Pricing" })).toBeInTheDocument()
  })

  it("StatusDot tones, pulse, label", () => {
    const { rerender } = render(<StatusDot label="Online" />)
    expect(screen.getByText("Online")).toBeInTheDocument()
    rerender(<StatusDot tone="brand" pulse />)
    rerender(<StatusDot tone="danger" pulse label="Down" />)
    expect(screen.getByText("Down")).toBeInTheDocument()
  })

  it("GlassPanel flag combinations", () => {
    const { rerender } = render(<GlassPanel>plain</GlassPanel>)
    expect(screen.getByText("plain").className).toContain("rounded-xl")
    rerender(
      <GlassPanel elevated brand tinted panel>
        fancy
      </GlassPanel>,
    )
    const el = screen.getByText("fancy")
    expect(el.className).toContain("rounded-2xl")
  })

  it("GradientDivider orientations", () => {
    const { rerender } = render(<GradientDivider />)
    expect(screen.getByRole("separator")).toHaveAttribute("aria-orientation", "horizontal")
    rerender(<GradientDivider vertical />)
    expect(screen.getByRole("separator")).toHaveAttribute("aria-orientation", "vertical")
  })

  it("GradientPill icon variants and animated", () => {
    const { rerender } = render(<GradientPill icon={Star}>Pill text</GradientPill>)
    expect(screen.getByText("Pill text")).toBeInTheDocument()
    rerender(<GradientPill hugeIcon={InfoIcon} animated>Huge pill</GradientPill>)
    expect(screen.getByText("Huge pill").closest("span")?.className).toContain("animate-gradient-x")
    rerender(<GradientPill>bare</GradientPill>)
    expect(screen.getByText("bare")).toBeInTheDocument()
  })

  it("GradientText tones and animate", () => {
    const { rerender } = render(<GradientText>Brand</GradientText>)
    expect(screen.getByText("Brand")).toBeInTheDocument()
    rerender(
      <GradientText tone="cool" animate>
        Cool
      </GradientText>,
    )
    expect(screen.getByText("Cool").className).toContain("animate-gradient-x")
  })

  it("SectionHeading eyebrow/description/align/as", () => {
    const { rerender } = render(
      <SectionHeading eyebrow="Eye" title="Main title" description="Desc text" />,
    )
    expect(screen.getByRole("heading", { name: "Main title" }).tagName).toBe("H2")
    expect(screen.getByText("Desc text")).toBeInTheDocument()
    rerender(<SectionHeading title="Alt" align="left" as="h1" />)
    expect(screen.getByRole("heading", { name: "Alt" }).tagName).toBe("H1")
  })

  it("TextLink arrow and external/internal targets", () => {
    const { rerender } = render(
      <TextLink href="/docs" showArrow>
        Docs
      </TextLink>,
    )
    expect(screen.getByRole("link", { name: /Docs/ })).toHaveAttribute("href", "/docs")
    rerender(
      <TextLink href="https://example.com" external>
        Ext
      </TextLink>,
    )
    const ext = screen.getByRole("link", { name: "Ext" })
    expect(ext).toHaveAttribute("target", "_blank")
    expect(ext).toHaveAttribute("rel", "noopener noreferrer")
    rerender(<TextLink href="/plain">Plain</TextLink>)
    expect(screen.getByRole("link", { name: "Plain" })).not.toHaveAttribute("target")
  })

  it("BrandLogo sizes, wordmark toggle, href", () => {
    const { rerender } = render(<BrandLogo />)
    expect(screen.getByRole("link")).toHaveAttribute("href", "/")
    expect(screen.getByText("Detect AI")).toBeInTheDocument()
    rerender(<BrandLogo size="sm" showWordmark={false} href="/home" />)
    expect(screen.getByRole("link")).toHaveAttribute("href", "/home")
    expect(screen.queryByText("Detect AI")).toBeNull()
    rerender(<BrandLogo size="lg" />)
    rerender(<BrandLogo size="nav" />)
  })

  it("BulletList renders items", () => {
    render(<BulletList items={["one", "two"]} className="m-4" />)
    expect(screen.getByText("one")).toBeInTheDocument()
    expect(screen.getByText("two")).toBeInTheDocument()
  })

  it("DetailCard renders label and children", () => {
    render(<DetailCard label="Plan">Pro</DetailCard>)
    expect(screen.getByText("Plan")).toBeInTheDocument()
    expect(screen.getByText("Pro")).toBeInTheDocument()
  })

  it("Marquee repeats content with variants and style vars", () => {
    const { rerender } = render(<Marquee repeat={2}>scrolling</Marquee>)
    expect(screen.getAllByText("scrolling")).toHaveLength(2)
    rerender(
      <Marquee repeat={1} vertical reverse pauseOnHover fadeEdges duration="9s" gap="2rem">
        v-content
      </Marquee>,
    )
    expect(screen.getByText("v-content")).toBeInTheDocument()
  })

  it("Spinner and Skeleton render with merged classes", () => {
    const { rerender } = render(<Spinner className="size-8" />)
    rerender(<Skeleton className="h-4" />)
    const skel = document.querySelector('[data-slot="skeleton"]')
    expect(skel?.className).toContain("h-4")
  })
})
