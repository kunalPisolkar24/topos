import { render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { beforeEach, describe, expect, it, vi } from "vitest"
import { framerMockState } from "framer-motion"

vi.mock("framer-motion")

import { ChatEmptyState } from "@/features/chat/components/chat-empty-state/chat-empty-state"
import { EMPTY_STATE_SUBTITLE, FEATURES, MODELS } from "@/features/chat/components/chat-empty-state/constants"
import { AnalysisErrorCard } from "@/features/chat/components/analysis-progress/analysis-error-card"
import { AnalysisProgressCard } from "@/features/chat/components/analysis-progress/analysis-progress-card"
import { ProgressMeter } from "@/features/chat/components/analysis-progress/progress-meter"
import { AnalysisHighlightPanel } from "@/features/chat/components/analysis-result/analysis-highlight-panel"
import { AnalysisResultView } from "@/features/chat/components/analysis-result/analysis-result"
import { HighlightedSegment } from "@/features/chat/components/analysis-result/highlighted-segment"
import { ScoreMeter } from "@/features/chat/components/analysis-result/score-meter"
import { VerdictChip } from "@/features/chat/components/analysis-result/verdict-chip"
import { MessageItem } from "@/features/chat/components/message-list/message-item"
import { UserMessageBubble } from "@/features/chat/components/message-list/user-message-bubble"
import { LoadingOlderRow } from "@/features/chat/components/loading-older-row"
import { PanelHairline } from "@/features/chat/components/panel-hairline"
import type { AnalysisResult } from "@/features/chat/interfaces"

const analysis: AnalysisResult = {
  model: "flare",
  label: "AI",
  confidence: 0.91,
  scores: { human: 0.09, ai: 0.91 },
  highlights: [{ charStart: 6, charEnd: 11, aiConfidence: 0.87, label: "AI" }],
}

beforeEach(() => {
  framerMockState.reducedMotion = false
})

describe("MessageItem dispatch by role/status", () => {
  it("user role renders the bubble with content", () => {
    render(<MessageItem message={{ id: "1", role: "user", content: "hello there" }} />)
    expect(screen.getByText("hello there")).toBeInTheDocument()
  })

  it("running with progress renders the progress card with meter and status", () => {
    render(
      <MessageItem
        message={{
          id: "2",
          role: "assistant",
          content: "",
          status: "running",
          progress: { model: "spark", processedChunks: 3, totalChunks: 12 },
        }}
      />,
    )
    expect(screen.getByRole("progressbar")).toHaveAttribute("aria-valuenow", "25")
    expect(screen.getByText(/Spark/)).toBeInTheDocument()
  })

  it("failed renders error card with message and retry wiring", async () => {
    const onRetry = vi.fn()
    render(
      <MessageItem
        message={{
          id: "3",
          role: "assistant",
          content: "",
          status: "failed",
          error: "stream died",
          errorKind: "rate_limited",
        }}
        onRetry={onRetry}
      />,
    )
    expect(screen.getByText("stream died")).toBeInTheDocument()
    expect(screen.getByText("Analysis failed")).toBeInTheDocument()
    await userEvent.click(screen.getByRole("button", { name: /Retry/ }))
    expect(onRetry).toHaveBeenCalledTimes(1)
  })

  it("cancelled without error uses fallback message and cancelled title", () => {
    render(
      <MessageItem
        message={{ id: "4", role: "assistant", content: "", status: "cancelled" }}
        onRetry={vi.fn()}
      />,
    )
    expect(screen.getByText("This analysis did not complete.")).toBeInTheDocument()
    expect(screen.getByText("Analysis cancelled")).toBeInTheDocument()
  })

  it("retry disabled state propagates from isRetryDisabled", () => {
    render(
      <MessageItem
        message={{ id: "5", role: "assistant", content: "", status: "failed", error: "x" }}
        onRetry={vi.fn()}
        isRetryDisabled
      />,
    )
    expect(screen.getByRole("button", { name: /Retry/ })).toBeDisabled()
  })

  it("completed with analysis renders result card, verdict, scores and highlight", () => {
    render(
      <MessageItem
        message={{ id: "6", role: "assistant", content: "", status: "completed", analysis }}
        sourceText="before AI segment after"
      />,
    )
    expect(screen.getByText("Flare")).toBeInTheDocument()
    expect(screen.getAllByText("AI").length).toBeGreaterThan(0)
    expect(screen.getByText("Passage Breakdown")).toBeInTheDocument()
    expect(screen.getAllByText(/before/).length).toBeGreaterThan(0)
  })

  it("completed without analysis and running without progress render nothing", () => {
    const { container, rerender } = render(
      <MessageItem message={{ id: "7", role: "assistant", content: "", status: "completed" }} />,
    )
    expect(container).toBeEmptyDOMElement()
    rerender(
      <MessageItem message={{ id: "8", role: "assistant", content: "", status: "running" }} />,
    )
    expect(container).toBeEmptyDOMElement()
  })
})

describe("UserMessageBubble", () => {
  it("renders content under both motion preferences", () => {
    const { rerender } = render(<UserMessageBubble content="motion ok" />)
    expect(screen.getByText("motion ok")).toBeInTheDocument()
    framerMockState.reducedMotion = true
    rerender(<UserMessageBubble content="reduced ok" />)
    expect(screen.getByText("reduced ok")).toBeInTheDocument()
  })
})

describe("AnalysisProgress pieces", () => {
  it("ProgressMeter determinate shows percentage; indeterminate omits valuenow", () => {
    const { rerender } = render(<ProgressMeter processedChunks={1} totalChunks={4} />)
    expect(screen.getByRole("progressbar")).toHaveAttribute("aria-valuenow", "25")
    rerender(<ProgressMeter processedChunks={0} totalChunks={0} />)
    expect(screen.getByRole("progressbar")).not.toHaveAttribute("aria-valuenow")
    framerMockState.reducedMotion = true
    rerender(<ProgressMeter processedChunks={2} totalChunks={0} />)
    expect(screen.getByRole("progressbar")).not.toHaveAttribute("aria-valuenow")
  })

  it("AnalysisProgressCard shows model display name and status text", () => {
    render(
      <AnalysisProgressCard
        progress={{ model: "flare", processedChunks: 5, totalChunks: 10 }}
      />,
    )
    expect(screen.getByLabelText("Analysis in progress")).toBeInTheDocument()
    expect(screen.getByText(/Flare/)).toBeInTheDocument()
    expect(screen.getByText(/5/)).toBeInTheDocument()
  })

  it("AnalysisErrorCard usage-limit shows upgrade link instead of retry", () => {
    render(
      <AnalysisErrorCard
        status="failed"
        error="limit hit"
        errorKind="usage_limit_exceeded"
        onRetry={vi.fn()}
      />,
    )
    const link = screen.getByRole("link", { name: /Upgrade Plan/ })
    expect(link).toHaveAttribute("href", "/upgrade")
    expect(screen.queryByRole("button", { name: /Retry/ })).toBeNull()
  })

  it("AnalysisErrorCard without onRetry and without usage limit shows no action button", () => {
    render(<AnalysisErrorCard status="failed" error="plain failure" />)
    expect(screen.getByText("plain failure")).toBeInTheDocument()
    expect(screen.queryByRole("button")).toBeNull()
  })
})

describe("AnalysisResult pieces", () => {
  it("ScoreMeter renders human/ai percentages and AI progressbar value", () => {
    render(<ScoreMeter scores={{ human: 0.25, ai: 0.75 }} />)
    expect(screen.getByRole("progressbar", { name: "AI likelihood" })).toHaveAttribute(
      "aria-valuenow",
      "75",
    )
    expect(screen.getByText("25%")).toBeInTheDocument()
    expect(screen.getByText("75%")).toBeInTheDocument()
  })

  it("VerdictChip renders both labels", () => {
    const { rerender } = render(<VerdictChip label="AI" />)
    expect(screen.getByText("AI")).toBeInTheDocument()
    rerender(<VerdictChip label="Human" />)
    expect(screen.getByText("Human")).toBeInTheDocument()
  })

  it("HighlightedSegment plain/AI/Human tones with confidence title and default 0", () => {
    const { rerender } = render(
      <HighlightedSegment segment={{ text: "plain seg", tone: "plain" }} />,
    )
    expect(screen.getByText("plain seg")).toBeInTheDocument()
    rerender(
      <HighlightedSegment segment={{ text: "ai seg", tone: "AI", aiConfidence: 0.5 }} />,
    )
    expect(screen.getByText("ai seg")).toHaveAttribute("title", "AI confidence 50%")
    rerender(<HighlightedSegment segment={{ text: "human seg", tone: "Human" }} />)
    expect(screen.getByText("human seg")).toHaveAttribute("title", "AI confidence 0%")
  })

  it("AnalysisResultView renders card plus highlight panel; reduced motion branch", () => {
    render(<AnalysisResultView result={analysis} sourceText="before AI segment after" />)
    expect(screen.getByText("Passage Breakdown")).toBeInTheDocument()
    framerMockState.reducedMotion = true
    render(<AnalysisResultView result={analysis} sourceText="" />)
    expect(screen.getAllByText("Flare").length).toBeGreaterThan(0)
  })

  it("highlight panel: empty source/highlights render null; long text collapses and expands", async () => {
    const { container, rerender } = render(
      <AnalysisHighlightPanel sourceText="" highlights={analysis.highlights} />,
    )
    expect(container).toBeEmptyDOMElement()
    rerender(<AnalysisHighlightPanel sourceText="abc" highlights={[]} />)
    expect(container).toBeEmptyDOMElement()

    const longSource = `${"x".repeat(700)} AI tail`
    rerender(
      <AnalysisHighlightPanel key="long" sourceText={longSource} highlights={analysis.highlights} />,
    )
    expect(screen.getByText("Passage Breakdown")).toBeInTheDocument()
    const toggle = screen.getByRole("button", { name: /Expand/ })
    expect(toggle).toHaveAttribute("aria-expanded", "false")
    await userEvent.click(toggle)
    expect(screen.getByRole("button", { name: /Collapse/ })).toHaveAttribute(
      "aria-expanded",
      "true",
    )
  })
})

describe("empty state and misc rows", () => {
  it("ChatEmptyState renders features, model cards, and subtitle", () => {
    render(<ChatEmptyState />)
    for (const feature of FEATURES) {
      expect(screen.getByText(feature.label)).toBeInTheDocument()
    }
    for (const model of MODELS) {
      expect(screen.getByText(model.name)).toBeInTheDocument()
      expect(screen.getByText(model.description)).toBeInTheDocument()
    }
    expect(screen.getByText(EMPTY_STATE_SUBTITLE)).toBeInTheDocument()
  })

  it("LoadingOlderRow shows status label and PanelHairline renders decorative span", () => {
    const { container } = render(
      <>
        <LoadingOlderRow label="Loading older messages…" />
        <PanelHairline />
      </>,
    )
    expect(screen.getByRole("status")).toHaveTextContent("Loading older messages…")
    expect(container.querySelector('span[aria-hidden="true"]')).not.toBeNull()
  })
})
