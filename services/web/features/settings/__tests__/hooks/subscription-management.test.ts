import { act, renderHook, waitFor } from "@testing-library/react"
import { beforeEach, describe, expect, it, vi } from "vitest"

import { useManageSubscriptionDialog } from "@/features/settings/hooks/billing/subscription/use-manage-subscription-dialog"
import { usePlanCard } from "@/features/settings/hooks/billing/subscription/use-plan-card"
import { useSubscriptionActionSelection } from "@/features/settings/hooks/billing/subscription/use-subscription-action-selection"
import { useSubscriptionManagement } from "@/features/settings/hooks/billing/subscription/use-subscription-management"
import type { SubscriptionActionOption } from "@/features/settings/hooks/billing/subscription/interfaces"
import { AuthedFetchError } from "@/features/settings/services/query-fetcher"
import { submitSubscriptionManagement } from "@/features/settings/services/billing/subscription-management"
import type { Subscription } from "@/lib/users/types"
import { createTestQueryClient, deferred, queryClientWrapper } from "@/__tests__/support/test-utils"

const mocks = vi.hoisted(() => ({
  toastAdd: vi.fn(),
  submitSubscriptionManagement: vi.fn(),
  fetchAuthedJson: vi.fn(),
}))

vi.mock("@/components/ui/toast", () => ({ toast: { add: mocks.toastAdd } }))

vi.mock("@/features/settings/services/billing/subscription-management", () => ({
  submitSubscriptionManagement: mocks.submitSubscriptionManagement,
}))

vi.mock("@/features/settings/services/query-fetcher", () => ({
  fetchAuthedJson: mocks.fetchAuthedJson,
  AuthedFetchError: class AuthedFetchError extends Error {
    constructor(
      message: string,
      readonly code?: string,
    ) {
      super(message)
      this.name = "AuthedFetchError"
    }
  },
}))

function render<T>(hook: () => T, client = createTestQueryClient()) {
  return { client, ...renderHook(hook, { wrapper: queryClientWrapper(client) }) }
}

function subscription(overrides: Partial<Subscription> = {}): Subscription {
  return {
    id: "sub-1",
    status: "active",
    priceId: "price-1",
    customerId: "cus-1",
    environment: "production",
    currencyCode: "USD",
    currentPeriodStart: "2030-06-01T12:00:00.000Z",
    currentPeriodEnd: "2030-07-01T12:00:00.000Z",
    nextBilledAt: null,
    scheduledAction: null,
    scheduledEffectiveAt: null,
    scheduledResumeAt: null,
    cancelRequestedAt: null,
    canceledAt: null,
    pausedAt: null,
    startedAt: null,
    address: null,
    ...overrides,
  }
}

function option(overrides: Partial<SubscriptionActionOption> = {}): SubscriptionActionOption {
  return {
    kind: "pause",
    title: "Pause",
    description: "",
    resumeMode: null,
    cancelTiming: null,
    ...overrides,
  }
}

beforeEach(() => {
  mocks.toastAdd.mockReset()
  mocks.submitSubscriptionManagement.mockReset()
  mocks.fetchAuthedJson.mockReset()
})

describe("useSubscriptionActionSelection", () => {
  const actions = [
    option({ kind: "pause" }),
    option({ kind: "cancel", cancelTiming: "immediate-only" }),
    option({ kind: "resume", resumeMode: "date-only" }),
    option({ kind: "removeScheduledChange" }),
  ]

  it("starts unselected with next-period timing and cannot submit", () => {
    const { result } = renderHook(() =>
      useSubscriptionActionSelection({ subscription: subscription(), actions }),
    )
    expect(result.current.selectedOption).toBeNull()
    expect(result.current.timing).toBe("next_billing_period")
    expect(result.current.pauseResume).toBe("manual")
    expect(result.current.resumeWhen).toBe("now")
    expect(result.current.resumeDateKey).toBeNull()
    expect(result.current.canSubmit).toBe(false)
  })

  it("selecting pause defaults to manual resume and can submit", () => {
    const { result } = renderHook(() =>
      useSubscriptionActionSelection({ subscription: subscription(), actions }),
    )
    act(() => result.current.selectAction(actions[0] as SubscriptionActionOption))
    expect(result.current.selectedOption?.kind).toBe("pause")
    expect(result.current.canSubmit).toBe(true)

    act(() => result.current.onPauseResumeChange("date"))
    expect(result.current.canSubmit).toBe(false)
    act(() => result.current.onResumeDateChange("2030-08-01"))
    expect(result.current.canSubmit).toBe(true)
    act(() => result.current.onTimingChange("immediately"))
    expect(result.current.timing).toBe("immediately")
  })

  it("selecting an immediate-only cancel forces immediate timing", () => {
    const { result } = renderHook(() =>
      useSubscriptionActionSelection({ subscription: subscription(), actions }),
    )
    act(() => result.current.selectAction(actions[1] as SubscriptionActionOption))
    expect(result.current.timing).toBe("immediately")
    expect(result.current.canSubmit).toBe(true)
  })

  it("selecting a date-only resume forces date mode and seeds the scheduled resume date", () => {
    const sub = subscription({ scheduledResumeAt: "2030-05-17T12:00:00.000Z" })
    const { result } = renderHook(() => useSubscriptionActionSelection({ subscription: sub, actions }))
    act(() => result.current.selectAction(actions[2] as SubscriptionActionOption))
    expect(result.current.resumeWhen).toBe("date")
    expect(result.current.resumeDateKey).toMatch(/^2030-05-1/)
    expect(result.current.canSubmit).toBe(true)

    act(() => result.current.onResumeWhenChange("now"))
    expect(result.current.canSubmit).toBe(true)
    act(() => result.current.onResumeDateChange(null))
    act(() => result.current.onResumeWhenChange("date"))
    expect(result.current.canSubmit).toBe(false)
  })

  it("resetSelection clears only the selection", () => {
    const { result } = renderHook(() =>
      useSubscriptionActionSelection({ subscription: subscription(), actions }),
    )
    act(() => result.current.selectAction(actions[0] as SubscriptionActionOption))
    act(() => result.current.resetSelection())
    expect(result.current.selectedOption).toBeNull()
  })
})

describe("useSubscriptionManagement", () => {
  it("submits, caches the subscription, invalidates usage and toasts success copy", async () => {
    const updated = subscription({ status: "canceled" })
    mocks.submitSubscriptionManagement.mockResolvedValue(updated)
    const client = createTestQueryClient()
    const invalidate = vi.spyOn(client, "invalidateQueries")
    const { result } = render(() => useSubscriptionManagement(), client)

    const input = { action: "cancel", effectiveFrom: "immediately" } as const
    act(() => result.current.submitManagement(input))
    await waitFor(() => expect(mocks.toastAdd).toHaveBeenCalled())
    expect(submitSubscriptionManagement).toHaveBeenCalledWith(client, input)
    expect(client.getQueryData(["subscription"])).toEqual(updated)
    expect(invalidate).toHaveBeenCalledWith({ queryKey: ["usage"] })
    expect(mocks.toastAdd).toHaveBeenCalledWith(
      expect.objectContaining({ title: "Subscription canceled", type: "success" }),
    )
    expect(result.current.isSubmitting).toBe(false)
  })

  it("maps failed_precondition errors (locked copy) and reset clears them", async () => {
    mocks.submitSubscriptionManagement.mockRejectedValue(
      new AuthedFetchError("Unable to load data", "failed_precondition"),
    )
    const { result } = render(() => useSubscriptionManagement())
    act(() => result.current.submitManagement({ action: "cancel", effectiveFrom: "immediately" }))
    await waitFor(() => expect(result.current.errorMessage).toContain("already has a scheduled change"))
    act(() => result.current.reset())
    await waitFor(() => expect(result.current.errorMessage).toBeNull())
  })

  it("maps invalid_argument with a date input to the date-specific copy", async () => {
    mocks.submitSubscriptionManagement.mockRejectedValue(
      new AuthedFetchError("Unable to load data", "invalid_argument"),
    )
    const { result } = render(() => useSubscriptionManagement())
    act(() =>
      result.current.submitManagement({
        action: "pause",
        effectiveFrom: "immediately",
        resumeAt: "2030-08-01T00:00:00.000Z",
      }),
    )
    await waitFor(() => expect(result.current.errorMessage).toBe("Please check the dates and try again."))
  })
})

describe("useManageSubscriptionDialog", () => {
  it("walks open -> select pause -> confirm -> closed, and back/reset paths", async () => {
    mocks.submitSubscriptionManagement.mockResolvedValue(subscription())
    const { result } = render(() => useManageSubscriptionDialog({ subscription: subscription() }))

    expect(result.current.open).toBe(false)
    expect(result.current.actions.map((a) => a.kind)).toEqual(["pause", "cancel"])

    act(() => result.current.onOpenManage())
    expect(result.current.open).toBe(true)
    expect(result.current.step).toBe("choose")

    const pause = result.current.actions[0] as SubscriptionActionOption
    act(() => result.current.onSelectAction(pause))
    expect(result.current.step).toBe("configure")
    expect(result.current.canSubmit).toBe(true)

    act(() => result.current.onBack())
    expect(result.current.step).toBe("choose")
    expect(result.current.selectedOption).toBeNull()

    act(() => result.current.onSelectAction(pause))
    act(() => result.current.onConfirm())
    await waitFor(() => expect(result.current.open).toBe(false))
    expect(result.current.step).toBe("choose")
    expect(submitSubscriptionManagement).toHaveBeenCalledWith(
      expect.anything(),
      expect.objectContaining({ action: "pause" }),
    )

    act(() => result.current.onOpenManage())
    act(() => result.current.onSelectAction(pause))
    act(() => result.current.onOpenChange(false))
    expect(result.current.open).toBe(false)
    expect(result.current.step).toBe("choose")
    expect(result.current.selectedOption).toBeNull()
  })

  it("confirm is a no-op without a submittable, buildable selection", async () => {
    mocks.submitSubscriptionManagement.mockResolvedValue(subscription())
    const { result } = render(() => useManageSubscriptionDialog({ subscription: subscription() }))
    act(() => result.current.onOpenManage())
    act(() => result.current.onConfirm())
    expect(submitSubscriptionManagement).not.toHaveBeenCalled()

    const pause = result.current.actions[0] as SubscriptionActionOption
    act(() => result.current.onSelectAction(pause))
    act(() => result.current.onPauseResumeChange("date"))
    expect(result.current.canSubmit).toBe(false)
    act(() => result.current.onConfirm())
    expect(submitSubscriptionManagement).not.toHaveBeenCalled()
  })

  it("blocks close/back while submitting and keeps the dialog open on failure", async () => {
    const gate = deferred<Subscription>()
    mocks.submitSubscriptionManagement.mockReturnValue(gate.promise)
    const { result } = render(() => useManageSubscriptionDialog({ subscription: subscription() }))
    act(() => result.current.onOpenManage())
    act(() => result.current.onSelectAction(result.current.actions[0] as SubscriptionActionOption))
    act(() => result.current.onConfirm())
    await waitFor(() => expect(result.current.isSubmitting).toBe(true))

    act(() => result.current.onOpenChange(false))
    expect(result.current.open).toBe(true)
    act(() => result.current.onBack())
    expect(result.current.step).toBe("configure")

    await act(async () => gate.reject(new Error("boom")))
    await waitFor(() => expect(result.current.errorMessage).not.toBeNull())
    expect(result.current.open).toBe(true)
  })
})

describe("usePlanCard", () => {
  it("shows the fetched subscription display and exposes the manage dialog", async () => {
    mocks.fetchAuthedJson.mockResolvedValue({ subscription: subscription() })
    const { result } = render(() => usePlanCard({ hasPremiumUsage: false }))
    await waitFor(() => expect(result.current.subscription).toMatchObject({ id: "sub-1" }))
    expect(result.current.display).toMatchObject({ kind: "active", isPremium: true, canManage: true })

    act(() => result.current.onManageSubscription())
    expect(result.current.manageDialog.open).toBe(true)
  })

  it("falls back to premium display from usage when no subscription exists", async () => {
    mocks.fetchAuthedJson.mockResolvedValue({ subscription: null })
    const { result } = render(() => usePlanCard({ hasPremiumUsage: true }))
    await waitFor(() => expect(result.current.display).toMatchObject({ kind: "active", badgeLabel: "Premium" }))
    expect(result.current.subscription).toBeNull()
    expect(result.current.manageDialog.actions).toEqual([])
  })
})
