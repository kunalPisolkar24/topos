import { describe, expect, it } from "vitest"

import { PaymentAddressFormSchema } from "@/features/settings/schemas/payment-address-form"
import { ProfileFormSchema } from "@/features/settings/schemas/profile-form"
import { SubscriptionManagementSchema } from "@/features/settings/schemas/subscription-management"

describe("ProfileFormSchema", () => {
  it("accepts and trims valid names", () => {
    const result = ProfileFormSchema.safeParse({ firstName: " Ada ", lastName: " Lovelace " })
    expect(result.success).toBe(true)
    if (result.success) expect(result.data.firstName).toBe("Ada")
  })

  it.each([
    { firstName: "", lastName: "L" },
    { firstName: "A", lastName: "  " },
    { firstName: "a".repeat(51), lastName: "L" },
    { firstName: "A", lastName: "b".repeat(51) },
  ])("rejects %j", (value) => {
    expect(ProfileFormSchema.safeParse(value).success).toBe(false)
  })
})

const validAddress = {
  firstLine: "1 Main St",
  secondLine: "",
  city: "Springfield",
  region: "IL",
  postalCode: "62701",
  countryCode: "US",
}

describe("PaymentAddressFormSchema", () => {
  it("accepts a valid address and uppercases the country code", () => {
    const result = PaymentAddressFormSchema.safeParse({ ...validAddress, countryCode: "us" })
    expect(result.success).toBe(true)
    if (result.success) expect(result.data.countryCode).toBe("US")
  })

  it.each([
    { ...validAddress, firstLine: "a".repeat(1025) },
    { ...validAddress, secondLine: "a".repeat(1025) },
    { ...validAddress, city: "a".repeat(201) },
    { ...validAddress, region: "a".repeat(201) },
    { ...validAddress, postalCode: "a".repeat(201) },
    { ...validAddress, countryCode: "USA" },
    { ...validAddress, countryCode: "U1" },
    { ...validAddress, countryCode: "RU" },
    { ...validAddress, countryCode: "" },
  ])("rejects %j", (value) => {
    expect(PaymentAddressFormSchema.safeParse(value).success).toBe(false)
  })

  it("allows empty optional-ish lines within limits", () => {
    expect(PaymentAddressFormSchema.safeParse({ ...validAddress, firstLine: "", city: "" }).success).toBe(true)
  })
})

describe("SubscriptionManagementSchema", () => {
  const future = new Date(Date.now() + 86_400_000).toISOString()
  const past = new Date(Date.now() - 86_400_000).toISOString()

  it.each([
    { action: "cancel", effectiveFrom: "immediately" },
    { action: "cancel", effectiveFrom: "next_billing_period" },
    { action: "pause", effectiveFrom: "immediately" },
    { action: "pause", effectiveFrom: "immediately", resumeAt: future },
    { action: "resume", immediately: true },
    { action: "resume", immediately: false, at: future },
    { action: "removeScheduledChange" },
  ])("accepts %j", (value) => {
    expect(SubscriptionManagementSchema.safeParse(value).success).toBe(true)
  })

  it.each([
    { action: "cancel", effectiveFrom: "later" },
    { action: "pause", effectiveFrom: "immediately", resumeAt: past },
    { action: "pause", effectiveFrom: "immediately", resumeAt: "junk" },
    { action: "resume", immediately: true, at: future },
    { action: "resume", immediately: false },
    { action: "resume", immediately: false, at: past },
    { action: "unknown" },
  ])("rejects %j", (value) => {
    expect(SubscriptionManagementSchema.safeParse(value).success).toBe(false)
  })
})
