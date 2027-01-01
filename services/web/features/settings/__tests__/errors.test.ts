import { describe, expect, it } from "vitest"

import { paymentAddressUpdateErrorMessage } from "@/features/settings/hooks/billing/payment-address/errors"
import {
  subscriptionManagementErrorMessage,
  subscriptionSuccessText,
} from "@/features/settings/hooks/billing/subscription/errors"
import { updateProfileErrorMessage } from "@/features/settings/hooks/profile/errors"
import { AuthedFetchError } from "@/features/settings/services/query-fetcher"

describe("paymentAddressUpdateErrorMessage", () => {
  it("returns null without an error", () => {
    expect(paymentAddressUpdateErrorMessage(null)).toBeNull()
    expect(paymentAddressUpdateErrorMessage(undefined)).toBeNull()
    expect(paymentAddressUpdateErrorMessage("")).toBeNull()
  })

  it("maps invalid_argument to the invalid-description copy", () => {
    expect(paymentAddressUpdateErrorMessage(new AuthedFetchError("m", "invalid_argument"))).toBe(
      "Please check the address fields and try again.",
    )
  })

  it("falls back to the generic failure copy", () => {
    expect(paymentAddressUpdateErrorMessage(new AuthedFetchError("m", "other"))).toBe(
      "Unable to save your payment address. Please try again.",
    )
    expect(paymentAddressUpdateErrorMessage(new Error("m"))).toBe(
      "Unable to save your payment address. Please try again.",
    )
  })
})

describe("updateProfileErrorMessage", () => {
  it("returns null without an error", () => {
    expect(updateProfileErrorMessage(null)).toBeNull()
  })

  it("maps invalid_argument to field guidance", () => {
    expect(updateProfileErrorMessage(new AuthedFetchError("m", "invalid_argument"))).toBe(
      "Please check your first and last name and try again.",
    )
  })

  it("falls back generically", () => {
    expect(updateProfileErrorMessage(new Error("m"))).toBe("Unable to save your profile. Please try again.")
  })
})

describe("subscriptionSuccessText", () => {
  it.each([
    [{ action: "cancel", effectiveFrom: "immediately" }, "Subscription canceled"],
    [{ action: "cancel", effectiveFrom: "next_billing_period" }, "Cancellation scheduled"],
    [{ action: "pause", effectiveFrom: "immediately" }, "Subscription paused"],
    [{ action: "pause", effectiveFrom: "next_billing_period" }, "Pause scheduled"],
    [{ action: "resume", immediately: true }, "Subscription resumed"],
    [{ action: "resume", immediately: false, at: "2030-01-01T00:00:00.000Z" }, "Resume scheduled"],
    [{ action: "removeScheduledChange" }, "Scheduled change undone"],
  ] as const)("maps %j", (input, title) => {
    expect(subscriptionSuccessText(input as never).title).toBe(title)
  })
})

describe("subscriptionManagementErrorMessage", () => {
  it("returns null without an error", () => {
    expect(subscriptionManagementErrorMessage(null, undefined)).toBeNull()
  })

  it("maps failed_precondition to the locked copy", () => {
    expect(
      subscriptionManagementErrorMessage(new AuthedFetchError("m", "failed_precondition"), undefined),
    ).toBe("This subscription already has a scheduled change. Undo it before making another change.")
  })

  it("maps invalid_argument differently with and without a date input", () => {
    const err = new AuthedFetchError("m", "invalid_argument")
    expect(
      subscriptionManagementErrorMessage(err, { action: "pause", effectiveFrom: "immediately", resumeAt: "2030-01-01T00:00:00.000Z" }),
    ).toBe("Please check the dates and try again.")
    expect(
      subscriptionManagementErrorMessage(err, { action: "resume", immediately: false, at: "2030-01-01T00:00:00.000Z" }),
    ).toBe("Please check the dates and try again.")
    expect(
      subscriptionManagementErrorMessage(err, { action: "cancel", effectiveFrom: "immediately" }),
    ).toBe("That change isn't valid for this subscription. Please try again.")
    expect(subscriptionManagementErrorMessage(err, undefined)).toBe(
      "That change isn't valid for this subscription. Please try again.",
    )
    expect(
      subscriptionManagementErrorMessage(err, { action: "pause", effectiveFrom: "immediately" }),
    ).toBe("That change isn't valid for this subscription. Please try again.")
    expect(
      subscriptionManagementErrorMessage(err, { action: "resume", immediately: true }),
    ).toBe("That change isn't valid for this subscription. Please try again.")
  })

  it("falls back generically", () => {
    expect(subscriptionManagementErrorMessage(new Error("m"), undefined)).toBe(
      "Unable to update your subscription. Please try again.",
    )
  })
})
