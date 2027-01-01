import { describe, expect, it } from "vitest"

import type { PricingPlan } from "@/features/landing/interfaces"
import type { Subscription } from "@/lib/users/types"
import { checkoutCtaState } from "@/features/upgrade/utils/checkout-cta"
import { isEntitled } from "@/features/upgrade/utils/is-entitled"

const plan = {
  id: "flare",
  name: "Flare",
  description: "",
  price: { monthly: "$10", yearly: "$96" },
  features: [],
  cta: "Upgrade to Flare",
} as PricingPlan

describe("checkoutCtaState", () => {
  it.each([
    ["unconfigured", "Coming soon"],
    ["initializing", "Loading checkout…"],
    ["activating", "Activating Flare…"],
  ] as const)("disables the CTA while %s", (status, label) => {
    expect(checkoutCtaState(plan, status)).toEqual({ label, disabled: true })
  })

  it("uses the plan CTA and enables it when ready", () => {
    expect(checkoutCtaState(plan, "ready")).toEqual({ label: "Upgrade to Flare", disabled: false })
  })
})

const now = new Date("2030-06-15T12:00:00.000Z")

function subscription(overrides: Partial<Subscription> = {}): Subscription {
  return {
    id: "sub-1",
    status: "active",
    priceId: "price-1",
    customerId: "cus-1",
    environment: "production",
    currencyCode: "USD",
    currentPeriodStart: "2030-06-01T00:00:00.000Z",
    currentPeriodEnd: "2030-07-01T00:00:00.000Z",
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

describe("isEntitled", () => {
  it("is false without a subscription or for non-entitled statuses", () => {
    expect(isEntitled(null, now)).toBe(false)
    expect(isEntitled(subscription({ status: "canceled" }), now)).toBe(false)
    expect(isEntitled(subscription({ status: "paused" }), now)).toBe(false)
    expect(isEntitled(subscription({ status: "past_due" }), now)).toBe(false)
  })

  it("is true for active/trialing with a future period end", () => {
    expect(isEntitled(subscription(), now)).toBe(true)
    expect(isEntitled(subscription({ status: "trialing" }), now)).toBe(true)
  })

  it("is false once the period has ended or the date is unparseable", () => {
    expect(isEntitled(subscription({ currentPeriodEnd: "2030-06-01T00:00:00.000Z" }), now)).toBe(false)
    expect(isEntitled(subscription({ currentPeriodEnd: null }), now)).toBe(false)
    expect(isEntitled(subscription({ currentPeriodEnd: "not-a-date" }), now)).toBe(false)
  })

  it("is false only when a blocking scheduled action has taken effect", () => {
    expect(
      isEntitled(
        subscription({ scheduledAction: "cancel", scheduledEffectiveAt: "2030-06-01T00:00:00.000Z" }),
        now,
      ),
    ).toBe(false)
    expect(
      isEntitled(
        subscription({ scheduledAction: "pause", scheduledEffectiveAt: "2030-06-15T12:00:00.000Z" }),
        now,
      ),
    ).toBe(false)
    expect(
      isEntitled(
        subscription({ scheduledAction: "cancel", scheduledEffectiveAt: "2030-07-01T00:00:00.000Z" }),
        now,
      ),
    ).toBe(true)
    expect(
      isEntitled(subscription({ scheduledAction: "resume", scheduledEffectiveAt: "2030-06-01T00:00:00.000Z" }), now),
    ).toBe(true)
    expect(isEntitled(subscription({ scheduledAction: "cancel", scheduledEffectiveAt: null }), now)).toBe(true)
    expect(
      isEntitled(subscription({ scheduledAction: "cancel", scheduledEffectiveAt: "junk" }), now),
    ).toBe(true)
  })

  it("defaults `now` to the current time", () => {
    expect(isEntitled(subscription({ currentPeriodEnd: "2999-01-01T00:00:00.000Z" }))).toBe(true)
  })
})
