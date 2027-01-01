import { describe, expect, it } from "vitest"

import type { Subscription } from "@/lib/users/types"
import { getSubscriptionActions, getSubscriptionDisplay } from "@/features/settings/utils/billing/subscription-state"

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

describe("getSubscriptionDisplay", () => {
  it("shows Free without a subscription and no premium usage", () => {
    expect(getSubscriptionDisplay(null, false)).toMatchObject({
      kind: "free",
      heading: "Free plan",
      isPremium: false,
      showUpgrade: true,
      canManage: false,
      detail: null,
    })
  })

  it("shows Premium (unmanageable) without a subscription but with premium usage", () => {
    expect(getSubscriptionDisplay(null, true)).toMatchObject({
      kind: "active",
      badgeLabel: "Premium",
      isPremium: true,
      canManage: false,
      showUpgrade: false,
    })
  })

  it("shows canceled with and without a cancel date", () => {
    const withDate = getSubscriptionDisplay(
      subscription({ status: "canceled", canceledAt: "2030-01-15T12:00:00.000Z" }),
      false,
    )
    expect(withDate).toMatchObject({ kind: "canceled", badgeLabel: "Canceled", showUpgrade: true })
    expect(withDate.detail).toContain("2030")

    const withoutDate = getSubscriptionDisplay(subscription({ status: "canceled" }), false)
    expect(withoutDate.detail).toBe("Your subscription has been canceled.")
  })

  it("shows paused and scheduled resume", () => {
    const scheduled = getSubscriptionDisplay(
      subscription({ status: "paused", scheduledAction: "resume", scheduledEffectiveAt: "2030-02-01T12:00:00.000Z" }),
      false,
    )
    expect(scheduled.kind).toBe("scheduled_resume")
    expect(scheduled.detail).toContain("2030")
    expect(scheduled.isPremium).toBe(true)
    expect(scheduled.canManage).toBe(true)

    const plain = getSubscriptionDisplay(subscription({ status: "paused" }), false)
    expect(plain.kind).toBe("paused")
    expect(plain.detail).toBe("Premium access is paused until you resume.")

    const noDate = getSubscriptionDisplay(subscription({ status: "paused", scheduledAction: "resume" }), false)
    expect(noDate.kind).toBe("scheduled_resume")
    expect(noDate.detail).toBe("Premium access is paused until you resume.")
  })

  it("shows scheduled cancel using the effective date, else the period end, else a generic line", () => {
    const effective = getSubscriptionDisplay(
      subscription({ scheduledAction: "cancel", scheduledEffectiveAt: "2030-03-01T12:00:00.000Z" }),
      false,
    )
    expect(effective.kind).toBe("scheduled_cancel")
    expect(effective.detail).toContain("2030")

    const periodEnd = getSubscriptionDisplay(subscription({ scheduledAction: "cancel" }), false)
    expect(periodEnd.kind).toBe("scheduled_cancel")
    expect(periodEnd.detail).toContain("2030")

    const noDate = getSubscriptionDisplay(
      subscription({ scheduledAction: "cancel", currentPeriodEnd: null }),
      false,
    )
    expect(noDate.detail).toBe("Cancellation is scheduled — premium continues until then.")
  })

  it("shows scheduled pause with resume date, without it, and with no dates", () => {
    const full = getSubscriptionDisplay(
      subscription({
        scheduledAction: "pause",
        scheduledEffectiveAt: "2030-03-01T12:00:00.000Z",
        scheduledResumeAt: "2030-04-01T12:00:00.000Z",
      }),
      false,
    )
    expect(full.kind).toBe("scheduled_pause")
    expect(full.detail).toContain("Pauses on")
    expect(full.detail).toContain("Resumes on")

    const noResume = getSubscriptionDisplay(
      subscription({ scheduledAction: "pause", scheduledEffectiveAt: "2030-03-01T12:00:00.000Z" }),
      false,
    )
    expect(noResume.detail).toContain("Pauses on")
    expect(noResume.detail).not.toContain("Resumes on")

    const noDates = getSubscriptionDisplay(
      subscription({ scheduledAction: "pause", currentPeriodEnd: null }),
      false,
    )
    expect(noDates.detail).toBe("A pause is scheduled.")
  })

  it("shows past_due and trialing", () => {
    expect(getSubscriptionDisplay(subscription({ status: "past_due" }), false)).toMatchObject({
      kind: "past_due",
      detail: expect.stringContaining("did not go through"),
    })
    expect(getSubscriptionDisplay(subscription({ status: "trialing" }), false)).toMatchObject({
      kind: "trialing",
      detail: null,
      canManage: true,
    })
  })

  it("falls back to active; canManage only for active", () => {
    expect(getSubscriptionDisplay(subscription(), false)).toMatchObject({
      kind: "active",
      canManage: true,
      detail: null,
    })
    expect(getSubscriptionDisplay(subscription({ status: "incomplete" }), false)).toMatchObject({
      kind: "active",
      canManage: false,
    })
  })
})

describe("getSubscriptionActions", () => {
  it("returns [] without a subscription or when canceled", () => {
    expect(getSubscriptionActions(null)).toEqual([])
    expect(getSubscriptionActions(subscription({ status: "canceled" }))).toEqual([])
  })

  it("undoes a scheduled cancel, with and without a date", () => {
    const withDate = getSubscriptionActions(
      subscription({ scheduledAction: "cancel", scheduledEffectiveAt: "2030-03-01T12:00:00.000Z" }),
    )
    expect(withDate).toHaveLength(1)
    expect(withDate[0]).toMatchObject({ kind: "removeScheduledChange", title: "Undo scheduled cancellation" })
    expect(withDate[0]?.description).toContain("2030")

    const withoutDate = getSubscriptionActions(subscription({ scheduledAction: "cancel", currentPeriodEnd: null }))
    expect(withoutDate[0]?.description).toBe("Keep your subscription instead of canceling.")
  })

  it("undoes/changes a scheduled pause, with and without a resume date", () => {
    const actions = getSubscriptionActions(
      subscription({ scheduledAction: "pause", scheduledResumeAt: "2030-04-01T12:00:00.000Z" }),
    )
    expect(actions.map((a) => a.kind)).toEqual(["removeScheduledChange", "resume"])
    expect(actions[1]).toMatchObject({ resumeMode: "date-only" })
    expect(actions[1]?.description).toContain("2030")

    const withoutDate = getSubscriptionActions(subscription({ scheduledAction: "pause" }))
    expect(withoutDate[1]?.description).toBe(
      "Pick a new date for your subscription to resume after the pause.",
    )
  })

  it("undoes/resumes a scheduled resume while paused, with and without a date", () => {
    const actions = getSubscriptionActions(
      subscription({ status: "paused", scheduledAction: "resume", scheduledEffectiveAt: "2030-02-01T12:00:00.000Z" }),
    )
    expect(actions.map((a) => a.kind)).toEqual(["removeScheduledChange", "resume"])
    expect(actions[1]?.title).toBe("Resume subscription")
    expect(actions[1]?.description).toContain("2030")

    const withoutDate = getSubscriptionActions(subscription({ status: "paused", scheduledAction: "resume" }))
    expect(withoutDate[1]?.description).toBe("Resume now or pick a new date.")
  })

  it("offers resume + cancel for a plain paused subscription", () => {
    const actions = getSubscriptionActions(subscription({ status: "paused" }))
    expect(actions.map((a) => a.kind)).toEqual(["resume", "cancel"])
    expect(actions[1]).toMatchObject({ cancelTiming: "immediate-only" })
  })

  it("offers pause + cancel for active statuses", () => {
    for (const status of ["active", "trialing", "past_due"]) {
      const actions = getSubscriptionActions(subscription({ status }))
      expect(actions.map((a) => a.kind)).toEqual(["pause", "cancel"])
      expect(actions[1]).toMatchObject({ cancelTiming: "both" })
    }
  })

  it("returns [] for unrecognized statuses", () => {
    expect(getSubscriptionActions(subscription({ status: "incomplete" }))).toEqual([])
  })
})
