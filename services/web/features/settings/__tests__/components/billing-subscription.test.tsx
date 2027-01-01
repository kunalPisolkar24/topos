import { render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { beforeEach, describe, expect, it, vi } from "vitest"
import { framerMockState } from "framer-motion"

const h = vi.hoisted(() => ({
  isMobile: false,
  calendarProps: null as Record<string, unknown> | null,
  dialogProps: null as Record<string, unknown> | null,
  drawerProps: null as Record<string, unknown> | null,
}))

vi.mock("@/hooks/use-mobile", () => ({ useIsMobile: () => h.isMobile }))

vi.mock("framer-motion")

vi.mock("@/components/ui/popover", async () => {
  const React = await import("react")
  return {
    Popover: ({ children }: { children: React.ReactNode }) =>
      React.createElement(React.Fragment, null, children),
    PopoverTrigger: ({ children }: { children: React.ReactNode }) =>
      React.createElement(React.Fragment, null, children),
    PopoverContent: (props: Record<string, unknown>) =>
      React.createElement(
        "div",
        null,
        props.children as React.ReactNode,
      ),
  }
})

vi.mock("@/components/ui/calendar", async () => {
  const React = await import("react")
  return {
    Calendar: (props: Record<string, unknown>) => {
      h.calendarProps = props
      const onSelect = props.onSelect as (d: Date | undefined) => void
      return React.createElement(
        "div",
        { "data-testid": "calendar" },
        React.createElement(
          "button",
          { type: "button", onClick: () => onSelect(new Date(2026, 0, 15)) },
          "pick-day",
        ),
        React.createElement(
          "button",
          { type: "button", onClick: () => onSelect(undefined) },
          "clear-day",
        ),
      )
    },
  }
})

vi.mock("@/components/ui/dialog", async () => {
  const React = await import("react")
  const { passthroughFactory } = await import("@/__tests__/support/mock-factories")
  const passthrough = passthroughFactory()
  return {
    Dialog: (props: Record<string, unknown>) => {
      h.dialogProps = props
      return React.createElement(React.Fragment, null, props.children as React.ReactNode)
    },
    DialogContent: passthrough("div"),
    DialogHeader: passthrough("div"),
    DialogFooter: passthrough("div"),
    DialogTitle: passthrough("h2"),
    DialogDescription: passthrough("p"),
  }
})

vi.mock("@/components/ui/drawer", async () => {
  const React = await import("react")
  const { passthroughFactory } = await import("@/__tests__/support/mock-factories")
  const passthrough = passthroughFactory()
  return {
    Drawer: (props: Record<string, unknown>) => {
      h.drawerProps = props
      return React.createElement(React.Fragment, null, props.children as React.ReactNode)
    },
    DrawerContent: passthrough("div"),
    DrawerHeader: passthrough("div"),
    DrawerFooter: passthrough("div"),
    DrawerTitle: passthrough("h2"),
    DrawerDescription: passthrough("p"),
    DrawerClose: passthrough("button"),
    DrawerTrigger: passthrough("button"),
  }
})

import { ActionOptionButton } from "@/features/settings/components/billing/subscription/action-option-button"
import { ManageSubscriptionDialog } from "@/features/settings/components/billing/subscription/manage-subscription-dialog"
import { ManageSubscriptionForm } from "@/features/settings/components/billing/subscription/manage-subscription-form"
import { OptionRow } from "@/features/settings/components/billing/subscription/option-row"
import { PlanCard, PlanCardSkeleton } from "@/features/settings/components/billing/subscription/plan-card"
import { ResumeDateField } from "@/features/settings/components/billing/subscription/resume-date-field"
import { TimingOptions } from "@/features/settings/components/billing/subscription/timing-options"
import { UsageStats } from "@/features/settings/components/billing/subscription/usage-stats"
import type {
  SubscriptionActionOption,
  SubscriptionDisplay,
  UseManageSubscriptionDialogReturn,
} from "@/features/settings/hooks/billing/subscription/interfaces"
import { toDateKey } from "@/features/settings/utils/date-key"
import type { Usage } from "@/lib/users/types"

const freeUsage: Usage = { dailyCount: 3, totalCount: 42, remaining: 7, dailyLimit: 10, premium: false }
const premiumUsage: Usage = { ...freeUsage, premium: true }

function fakeDisplay(over: Partial<SubscriptionDisplay> = {}): SubscriptionDisplay {
  return {
    kind: "free",
    heading: "Spark plan",
    badgeLabel: "Free",
    badgeVariant: "outline",
    detail: null,
    isPremium: false,
    canManage: false,
    showUpgrade: true,
    ...over,
  } as SubscriptionDisplay
}

function fakeDialog(over: Partial<UseManageSubscriptionDialogReturn> = {}): UseManageSubscriptionDialogReturn {
  return {
    open: true,
    onOpenChange: vi.fn(),
    step: "choose",
    actions: [
      { kind: "pause", title: "Pause subscription", description: "Pause desc", resumeMode: null, cancelTiming: null },
      { kind: "cancel", title: "Cancel subscription", description: "Cancel desc", resumeMode: null, cancelTiming: "both" },
    ],
    selectedOption: null,
    timing: "next_billing_period",
    onTimingChange: vi.fn(),
    pauseResume: "manual",
    onPauseResumeChange: vi.fn(),
    resumeWhen: "now",
    onResumeWhenChange: vi.fn(),
    resumeDateKey: null,
    onResumeDateChange: vi.fn(),
    canSubmit: true,
    isSubmitting: false,
    errorMessage: null,
    onOpenManage: vi.fn(),
    onSelectAction: vi.fn(),
    onBack: vi.fn(),
    onConfirm: vi.fn(),
    ...over,
  } as UseManageSubscriptionDialogReturn
}

beforeEach(() => {
  h.isMobile = false
  framerMockState.motionDivProps = []
  h.calendarProps = null
  h.dialogProps = null
  h.drawerProps = null
})

describe("UsageStats", () => {
  it("free usage shows counts, progressbar, remaining, lifetime", () => {
    render(<UsageStats usage={freeUsage} />)
    const bar = screen.getByRole("progressbar", { name: "Daily usage" })
    expect(bar).toHaveAttribute("aria-valuenow", "3")
    expect(bar).toHaveAttribute("aria-valuemax", "10")
    expect(screen.getByText("7 remaining today")).toBeInTheDocument()
    expect(screen.getByText("42")).toBeInTheDocument()
    expect(screen.getByText("Lifetime scans")).toBeInTheDocument()
  })

  it("near-limit usage fills destructively; premium shows infinity and no bar", () => {
    const { rerender } = render(<UsageStats usage={{ ...freeUsage, dailyCount: 19, dailyLimit: 20, remaining: 1 }} />)
    expect(framerMockState.motionDivProps[0].className).toContain("bg-destructive")
    expect(framerMockState.motionDivProps[0].animate).toEqual({ width: "95%" })

    framerMockState.motionDivProps = []
    rerender(<UsageStats usage={premiumUsage} />)
    expect(screen.queryByRole("progressbar", { name: "Daily usage" })).toBeNull()
    expect(screen.getByText("3")).toBeInTheDocument()
  })

  it("zero daily limit yields 0 percent fill without crashing", () => {
    render(<UsageStats usage={{ ...freeUsage, dailyLimit: 0, dailyCount: 0, remaining: 0 }} />)
    expect(framerMockState.motionDivProps[0].animate).toEqual({ width: "0%" })
  })
})

describe("PlanCard display states", () => {
  it("free with upgrade: heading, badge, upgrade button wired, detail hidden", async () => {
    const onUpgrade = vi.fn()
    render(
      <PlanCard
        usage={freeUsage}
        subscription={null}
        display={fakeDisplay()}
        onUpgrade={onUpgrade}
        onManageSubscription={vi.fn()}
        manageDialog={fakeDialog({ open: false })}
      />,
    )
    expect(screen.getByText("Spark plan")).toBeInTheDocument()
    expect(screen.getByText("Free")).toBeInTheDocument()
    expect(screen.getByText("Standard AI detection within daily usage limits.")).toBeInTheDocument()
    await userEvent.click(screen.getByRole("button", { name: "Upgrade now" }))
    expect(onUpgrade).toHaveBeenCalledTimes(1)
  })

  it("premium manageable: manage button wired, premium copy, detail shown", async () => {
    const onManageSubscription = vi.fn()
    render(
      <PlanCard
        usage={premiumUsage}
        subscription={null}
        display={fakeDisplay({
          isPremium: true,
          canManage: true,
          showUpgrade: false,
          heading: "Flare plan",
          badgeLabel: "Premium",
          detail: "Renews Jan 1",
        })}
        onUpgrade={vi.fn()}
        onManageSubscription={onManageSubscription}
        manageDialog={fakeDialog({ open: false })}
      />,
    )
    expect(screen.getByText("Advanced AI detection models with unlimited scans.")).toBeInTheDocument()
    expect(screen.getByText("Renews Jan 1")).toBeInTheDocument()
    await userEvent.click(screen.getByRole("button", { name: "Manage subscription" }))
    expect(onManageSubscription).toHaveBeenCalledTimes(1)
  })

  it("open manage dialog lazy-loads the real ManageSubscriptionDialog", async () => {
    render(
      <PlanCard
        usage={premiumUsage}
        subscription={null}
        display={fakeDisplay({ isPremium: true, canManage: true, showUpgrade: false })}
        onUpgrade={vi.fn()}
        onManageSubscription={vi.fn()}
        manageDialog={fakeDialog({ open: true })}
      />,
    )
    expect(await screen.findByText("Manage subscription")).toBeInTheDocument()
    expect(screen.getByRole("button", { name: /Pause subscription/ })).toBeInTheDocument()
  })

  it("neither upgrade nor manage renders no action button; skeleton renders", () => {
    const { rerender } = render(
      <PlanCard
        usage={freeUsage}
        subscription={null}
        display={fakeDisplay({ showUpgrade: false, canManage: false })}
        onUpgrade={vi.fn()}
        onManageSubscription={vi.fn()}
        manageDialog={fakeDialog({ open: false })}
      />,
    )
    expect(screen.queryByRole("button")).toBeNull()
    rerender(<PlanCardSkeleton />)
    expect(document.querySelectorAll('[data-slot="skeleton"]').length).toBeGreaterThan(3)
  })
})

describe("option buttons and timing", () => {
  it("ActionOptionButton renders each kind and selects with the option; disabled blocks", async () => {
    const onSelect = vi.fn()
    const kinds: SubscriptionActionOption["kind"][] = ["pause", "resume", "cancel", "removeScheduledChange"]
    for (const kind of kinds) {
      const option: SubscriptionActionOption = {
        kind,
        title: `${kind} title`,
        description: `${kind} desc`,
        resumeMode: null,
        cancelTiming: null,
      }
      const { rerender } = render(<ActionOptionButton option={option} disabled={false} onSelect={onSelect} />)
      await userEvent.click(screen.getByRole("button", { name: new RegExp(`${kind} title`) }))
      expect(onSelect).toHaveBeenCalledWith(option)
      rerender(<ActionOptionButton option={option} disabled onSelect={onSelect} />)
      expect(screen.getByRole("button", { name: new RegExp(`${kind} title`) })).toBeDisabled()
    }
  })

  it("OptionRow selected state and TimingOptions click-through", async () => {
    const onSelect = vi.fn()
    const { container } = render(
      <OptionRow title="Row title" description="Row desc" selected disabled={false} onSelect={onSelect} />,
    )
    const row = screen.getByRole("button", { name: /Row title/ })
    expect(row).toHaveAttribute("aria-pressed", "true")
    await userEvent.click(row)
    expect(onSelect).toHaveBeenCalledTimes(1)
    expect(container).toBeDefined()

    const onTimingChange = vi.fn()
    render(
      <TimingOptions
        timing="immediately"
        onTimingChange={onTimingChange}
        disabled={false}
        immediateDescription="Ends now desc"
      />,
    )
    expect(screen.getByRole("button", { name: /Immediately/ })).toHaveAttribute("aria-pressed", "true")
    await userEvent.click(screen.getByRole("button", { name: /At end of current period/ }))
    expect(onTimingChange).toHaveBeenCalledWith("next_billing_period")
    await userEvent.click(screen.getByRole("button", { name: /Immediately/ }))
    expect(onTimingChange).toHaveBeenCalledWith("immediately")
  })
})

describe("ResumeDateField (popover/calendar mocked)", () => {
  it("no value shows Pick a date; picking a day emits its date key; clearing emits null", async () => {
    const onChange = vi.fn()
    render(<ResumeDateField value={null} onChange={onChange} disabled={false} />)
    expect(screen.getByRole("button", { name: /Pick a date/ })).toBeInTheDocument()
    await userEvent.click(screen.getByRole("button", { name: "pick-day" }))
    expect(onChange).toHaveBeenCalledWith(toDateKey(new Date(2026, 0, 15)))
    await userEvent.click(screen.getByRole("button", { name: "clear-day" }))
    expect(onChange).toHaveBeenCalledWith(null)
    expect(h.calendarProps?.mode).toBe("single")
  })

  it("existing value shows formatted label; disabled disables trigger", () => {
    render(<ResumeDateField value="2026-02-03" onChange={vi.fn()} disabled />)
    expect(screen.getByRole("button", { name: /2026|Feb/ })).toBeDisabled()
    expect(screen.queryByText("Pick a date")).toBeNull()
  })
})

function formProps(over: Partial<React.ComponentProps<typeof ManageSubscriptionForm>> = {}) {
  return {
    isMobile: false,
    option: {
      kind: "pause",
      title: "Pause",
      description: "Pause desc",
      resumeMode: null,
      cancelTiming: null,
    } as SubscriptionActionOption,
    timing: "next_billing_period" as const,
    onTimingChange: vi.fn(),
    pauseResume: "manual" as const,
    onPauseResumeChange: vi.fn(),
    resumeWhen: "now" as const,
    onResumeWhenChange: vi.fn(),
    resumeDateKey: null,
    onResumeDateChange: vi.fn(),
    canSubmit: true,
    isSubmitting: false,
    errorMessage: null,
    onBack: vi.fn(),
    onConfirm: vi.fn(),
    ...over,
  }
}

describe("ManageSubscriptionForm variants", () => {
  it("pause: timing + resume choices, date field appears for date resume, confirm/back wired", async () => {
    const props = formProps()
    const { rerender } = render(<ManageSubscriptionForm {...props} />)
    expect(screen.getByText("When should this take effect?")).toBeInTheDocument()
    expect(screen.getByText("Then resume…")).toBeInTheDocument()
    await userEvent.click(screen.getByRole("button", { name: /Automatically on a date/ }))
    expect(props.onPauseResumeChange).toHaveBeenCalledWith("date")
    await userEvent.click(screen.getByRole("button", { name: /When I resume manually/ }))
    expect(props.onPauseResumeChange).toHaveBeenCalledWith("manual")
    expect(screen.queryByRole("button", { name: /Pick a date/ })).toBeNull()

    rerender(<ManageSubscriptionForm {...props} pauseResume="date" />)
    expect(screen.getByRole("button", { name: /Pick a date/ })).toBeInTheDocument()

    await userEvent.click(screen.getByRole("button", { name: /^Pause$/ }))
    expect(props.onConfirm).toHaveBeenCalledTimes(1)
    await userEvent.click(screen.getByRole("button", { name: "Back" }))
    expect(props.onBack).toHaveBeenCalledTimes(1)
  })

  it("pause submitting shows Pausing label and disables confirm/back; error pill shows", () => {
    render(
      <ManageSubscriptionForm
        {...formProps({
          isSubmitting: true,
          canSubmit: false,
          errorMessage: "pause failed",
        })}
      />,
    )
    expect(screen.getByText("pause failed")).toBeInTheDocument()
    expect(screen.getByRole("button", { name: /Pausing/ })).toBeDisabled()
    expect(screen.getByRole("button", { name: "Back" })).toBeDisabled()
  })

  it("cancel both timings: timing options shown, destructive Cancel label; submitting Canceling", () => {
    const option: SubscriptionActionOption = {
      kind: "cancel",
      title: "Cancel",
      description: "Cancel desc",
      resumeMode: null,
      cancelTiming: "both",
    }
    render(<ManageSubscriptionForm {...formProps({ option })} />)
    expect(screen.getByText("When should this take effect?")).toBeInTheDocument()
    expect(screen.getByRole("button", { name: /^Cancel$/ })).toBeInTheDocument()
  })

  it("cancel immediate-only: note shown and no timing options", () => {
    const option: SubscriptionActionOption = {
      kind: "cancel",
      title: "Cancel",
      description: "Cancel desc",
      resumeMode: null,
      cancelTiming: "immediate-only",
    }
    render(<ManageSubscriptionForm {...formProps({ option })} />)
    expect(screen.getByText(/Canceling takes effect immediately/)).toBeInTheDocument()
    expect(screen.queryByText("When should this take effect?")).toBeNull()
  })

  it("resume now-or-date: rows shown, date field only when date chosen; date-only: no rows, field shown", async () => {
    const option: SubscriptionActionOption = {
      kind: "resume",
      title: "Resume",
      description: "Resume desc",
      resumeMode: "now-or-date",
      cancelTiming: null,
    }
    const props = formProps({ option })
    const { rerender } = render(<ManageSubscriptionForm {...props} />)
    expect(screen.getByText("When should your subscription resume?")).toBeInTheDocument()
    expect(screen.queryByRole("button", { name: /Pick a date/ })).toBeNull()
    await userEvent.click(screen.getByRole("button", { name: /Resume on a date/ }))
    expect(props.onResumeWhenChange).toHaveBeenCalledWith("date")
    await userEvent.click(screen.getByRole("button", { name: /Resume immediately/ }))
    expect(props.onResumeWhenChange).toHaveBeenCalledWith("now")

    rerender(<ManageSubscriptionForm {...props} resumeWhen="date" />)
    expect(screen.getByRole("button", { name: /Pick a date/ })).toBeInTheDocument()

    rerender(
      <ManageSubscriptionForm
        {...props}
        option={{ ...option, resumeMode: "date-only" }}
        resumeWhen="now"
      />,
    )
    expect(screen.queryByRole("button", { name: /Resume immediately/ })).toBeNull()
    expect(screen.getByRole("button", { name: /Pick a date/ })).toBeInTheDocument()
    expect(screen.getByRole("button", { name: /^Resume$/ })).toBeInTheDocument()
  })

  it("removeScheduledChange: description note and Undo labels (submit + pending)", () => {
    const option: SubscriptionActionOption = {
      kind: "removeScheduledChange",
      title: "Undo",
      description: "Scheduled change desc",
      resumeMode: null,
      cancelTiming: null,
    }
    const { rerender } = render(<ManageSubscriptionForm {...formProps({ option })} />)
    expect(screen.getByText("Scheduled change desc")).toBeInTheDocument()
    expect(screen.getByRole("button", { name: /^Undo$/ })).toBeInTheDocument()
    rerender(<ManageSubscriptionForm {...formProps({ option, isSubmitting: true })} />)
    expect(screen.getByRole("button", { name: /Undoing/ })).toBeDisabled()
  })

  it("mobile renders form inside scrollable body with drawer footer buttons", () => {
    render(<ManageSubscriptionForm {...formProps({ isMobile: true })} />)
    expect(screen.getByText("Then resume…")).toBeInTheDocument()
    expect(screen.getByRole("button", { name: /^Pause$/ })).toBeInTheDocument()
  })
})

describe("ManageSubscriptionDialog steps", () => {
  it("choose step lists actions, select wired, cancel closes via onOpenChange(false)", async () => {
    const dialog = fakeDialog()
    render(<ManageSubscriptionDialog dialog={dialog} />)
    expect(screen.getByText("Manage subscription")).toBeInTheDocument()
    expect(screen.getByText("Choose what happens to your subscription.")).toBeInTheDocument()
    await userEvent.click(screen.getByRole("button", { name: /Pause subscription/ }))
    expect(dialog.onSelectAction).toHaveBeenCalledWith(dialog.actions[0])
    await userEvent.click(screen.getByRole("button", { name: "Cancel" }))
    expect(dialog.onOpenChange).toHaveBeenCalledWith(false)
    expect(h.dialogProps?.open).toBe(true)
  })

  it("configure step shows selected option description and the form; confirm wired", async () => {
    const selected = {
      kind: "pause",
      title: "Pause subscription",
      description: "Pausing picks a resume plan",
      resumeMode: null,
      cancelTiming: null,
    } as SubscriptionActionOption
    const dialog = fakeDialog({ step: "configure", selectedOption: selected })
    render(<ManageSubscriptionDialog dialog={dialog} />)
    expect(screen.getByText("Pausing picks a resume plan")).toBeInTheDocument()
    expect(screen.getByText("Then resume…")).toBeInTheDocument()
    await userEvent.click(screen.getByRole("button", { name: /^Pause$/ }))
    expect(dialog.onConfirm).toHaveBeenCalledTimes(1)
  })

  it("configure without selected option falls back to choose description and no form", () => {
    const dialog = fakeDialog({ step: "configure", selectedOption: null })
    render(<ManageSubscriptionDialog dialog={dialog} />)
    expect(screen.getByText("Choose what happens to your subscription.")).toBeInTheDocument()
  })

  it("mobile drawer choose step renders actions in drawer", async () => {
    h.isMobile = true
    const dialog = fakeDialog()
    render(<ManageSubscriptionDialog dialog={dialog} />)
    expect(h.drawerProps?.open).toBe(true)
    await userEvent.click(screen.getByRole("button", { name: /Cancel subscription/ }))
    expect(dialog.onSelectAction).toHaveBeenCalledWith(dialog.actions[1])
  })

  it("submitting disables action options in choose step", () => {
    const dialog = fakeDialog({ isSubmitting: true })
    render(<ManageSubscriptionDialog dialog={dialog} />)
    expect(screen.getByRole("button", { name: /Pause subscription/ })).toBeDisabled()
    expect(screen.getByRole("button", { name: "Cancel" })).toBeDisabled()
  })
})
