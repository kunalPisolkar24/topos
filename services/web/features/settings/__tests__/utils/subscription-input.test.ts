import { describe, expect, it } from "vitest"

import type { SubscriptionActionOption } from "@/features/settings/hooks/billing/subscription/interfaces"
import type { Subscription } from "@/lib/users/types"
import { buildSubscriptionManagementInput } from "@/features/settings/utils/billing/subscription/build-subscription-input"
import { canSubmitSubscriptionAction, initialResumeDateKey } from "@/features/settings/utils/billing/subscription/selection"

function option(kind: SubscriptionActionOption["kind"], resumeMode: SubscriptionActionOption["resumeMode"] = null): SubscriptionActionOption {
  return { kind, title: "t", description: "d", resumeMode, cancelTiming: null }
}

describe("buildSubscriptionManagementInput", () => {
  it("builds cancel inputs for both timings", () => {
    expect(buildSubscriptionManagementInput(option("cancel"), "immediately", "manual", "now", null)).toEqual({
      action: "cancel",
      effectiveFrom: "immediately",
    })
    expect(
      buildSubscriptionManagementInput(option("cancel"), "next_billing_period", "manual", "now", null),
    ).toEqual({ action: "cancel", effectiveFrom: "next_billing_period" })
  })

  it("builds pause inputs, defaulting to no resume date for manual", () => {
    expect(buildSubscriptionManagementInput(option("pause"), "immediately", "manual", "now", null)).toEqual({
      action: "pause",
      effectiveFrom: "immediately",
    })
    const dated = buildSubscriptionManagementInput(
      option("pause"),
      "next_billing_period",
      "date",
      "now",
      "2030-08-15",
    )
    expect(dated?.action).toBe("pause")
    if (dated?.action === "pause") expect(dated.resumeAt).toContain("2030-08-1")
    expect(buildSubscriptionManagementInput(option("pause"), "immediately", "date", "now", null)).toBeNull()
    expect(buildSubscriptionManagementInput(option("pause"), "immediately", "date", "now", "")).toBeNull()
  })

  it("builds resume inputs for now and date, rejecting a missing date", () => {
    expect(buildSubscriptionManagementInput(option("resume"), "immediately", "manual", "now", null)).toEqual({
      action: "resume",
      immediately: true,
    })
    const dated = buildSubscriptionManagementInput(option("resume"), "immediately", "manual", "date", "2030-09-01")
    expect(dated?.action).toBe("resume")
    if (dated?.action === "resume") {
      expect(dated.immediately).toBe(false)
      expect(dated.at).toMatch(/^2030-0(8-31|9-01)/)
    }
    expect(buildSubscriptionManagementInput(option("resume"), "immediately", "manual", "date", "")).toBeNull()
    expect(buildSubscriptionManagementInput(option("resume"), "immediately", "manual", "date", null)).toBeNull()
  })

  it("builds removeScheduledChange", () => {
    expect(
      buildSubscriptionManagementInput(option("removeScheduledChange"), "immediately", "manual", "now", null),
    ).toEqual({ action: "removeScheduledChange" })
  })
})

describe("canSubmitSubscriptionAction", () => {
  it("requires an option", () => {
    expect(canSubmitSubscriptionAction(null, "manual", "now", null)).toBe(false)
  })

  it("pause needs manual choice or a date", () => {
    expect(canSubmitSubscriptionAction(option("pause"), "manual", "now", null)).toBe(true)
    expect(canSubmitSubscriptionAction(option("pause"), "date", "now", null)).toBe(false)
    expect(canSubmitSubscriptionAction(option("pause"), "date", "now", "2030-01-01")).toBe(true)
  })

  it("resume needs a date only when resuming by date", () => {
    expect(canSubmitSubscriptionAction(option("resume"), "manual", "date", null)).toBe(false)
    expect(canSubmitSubscriptionAction(option("resume"), "manual", "date", "2030-01-01")).toBe(true)
    expect(canSubmitSubscriptionAction(option("resume"), "manual", "now", null)).toBe(true)
  })

  it.each(["cancel", "removeScheduledChange"] as const)("always allows %s", (kind) => {
    expect(canSubmitSubscriptionAction(option(kind), "manual", "now", null)).toBe(true)
  })
})

function subscription(overrides: Partial<Subscription> = {}): Subscription {
  return {
    id: "sub-1",
    status: "active",
    priceId: "price-1",
    customerId: "cus-1",
    environment: "production",
    currencyCode: "USD",
    currentPeriodStart: null,
    currentPeriodEnd: null,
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

describe("initialResumeDateKey", () => {
  it("returns null without a subscription", () => {
    expect(initialResumeDateKey(option("resume", "date-only"), null)).toBeNull()
  })

  it("uses scheduledResumeAt for date-only resume options", () => {
    const sub = subscription({ scheduledResumeAt: "2030-05-17T12:00:00.000Z" })
    expect(initialResumeDateKey(option("resume", "date-only"), sub)).toMatch(/^2030-05-1/)
    expect(initialResumeDateKey(option("resume", "date-only"), subscription())).toBeNull()
  })

  it("uses scheduledEffectiveAt for now-or-date options when a resume is scheduled", () => {
    const sub = subscription({ scheduledAction: "resume", scheduledEffectiveAt: "2030-06-20T12:00:00.000Z" })
    expect(initialResumeDateKey(option("resume", "now-or-date"), sub)).toMatch(/^2030-06-2/)
    const otherAction = subscription({ scheduledAction: "pause", scheduledEffectiveAt: "2030-06-20T12:00:00.000Z" })
    expect(initialResumeDateKey(option("resume", "now-or-date"), otherAction)).toBeNull()
  })

  it("returns null for other option kinds", () => {
    const sub = subscription({ scheduledResumeAt: "2030-05-17T12:00:00.000Z", scheduledAction: "resume", scheduledEffectiveAt: "2030-06-20T12:00:00.000Z" })
    expect(initialResumeDateKey(option("cancel"), sub)).toBeNull()
    expect(initialResumeDateKey(option("pause"), sub)).toBeNull()
    expect(initialResumeDateKey(option("resume", null), sub)).toBeNull()
  })
})
