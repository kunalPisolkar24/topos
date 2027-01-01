import { render, screen } from "@testing-library/react"
import { describe, expect, it, vi } from "vitest"
import { framerMockState } from "framer-motion"

vi.mock("framer-motion")

import { Container } from "@/components/layout/container"
import { Section } from "@/components/layout/section"
import { FadeIn } from "@/components/motion/fade-in"

describe("layout primitives", () => {
  it("Container renders div with layout classes, merged className, and spread props", () => {
    render(
      <Container id="wrap" className="m-4" data-kind="page">
        contained
      </Container>,
    )
    const el = screen.getByText("contained")
    expect(el.tagName).toBe("DIV")
    expect(el).toHaveAttribute("id", "wrap")
    expect(el).toHaveAttribute("data-kind", "page")
    expect(el.className).toContain("max-w-5xl")
    expect(el.className).toContain("m-4")
  })

  it("Section renders section with spacing classes and merged className", () => {
    render(<Section className="m-2">sectioned</Section>)
    const el = screen.getByText("sectioned")
    expect(el.tagName).toBe("SECTION")
    expect(el.className).toContain("py-12")
    expect(el.className).toContain("m-2")
  })
})

describe("FadeIn", () => {
  it("uses defaults delay 0, duration 0.5, y 20, once true", () => {
    framerMockState.motionDivProps.length = 0
    render(<FadeIn className="p-4">fading</FadeIn>)
    expect(screen.getByText("fading")).toBeInTheDocument()
    const props = framerMockState.motionDivProps[0]
    expect(props.initial).toEqual({ opacity: 0, y: 20 })
    expect(props.whileInView).toEqual({ opacity: 1, y: 0 })
    expect(props.viewport).toEqual({ once: true })
    expect(props.transition).toEqual({ duration: 0.5, delay: 0 })
    expect(props.className).toContain("p-4")
  })

  it("respects overrides and forwards extra motion props", () => {
    framerMockState.motionDivProps.length = 0
    render(
      <FadeIn delay={0.2} duration={1.5} y={-10} once={false} id="fade-2">
        custom
      </FadeIn>,
    )
    const props = framerMockState.motionDivProps[0]
    expect(props.initial).toEqual({ opacity: 0, y: -10 })
    expect(props.viewport).toEqual({ once: false })
    expect(props.transition).toEqual({ duration: 1.5, delay: 0.2 })
    expect(props.id).toBe("fade-2")
  })
})
