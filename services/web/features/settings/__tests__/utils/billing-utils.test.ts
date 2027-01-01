import { describe, expect, it } from "vitest"

import type { PaymentMethod } from "@/lib/users/types"
import type { BillingAddress } from "@/lib/users/types"
import { describeMethod } from "@/features/settings/utils/billing/describe-payment-method"
import { formatPaymentAddress } from "@/features/settings/utils/billing/format-payment-address"
import {
  PADDLE_COUNTRY_OPTIONS,
  isPaddleSupportedCountryCode,
  paddleCountryOptionForCode,
  searchPaddleCountries,
} from "@/features/settings/utils/billing/paddle-countries"
import { paymentMethodSignature } from "@/features/settings/utils/billing/payment-method-signature"
import { formatMoney } from "@/features/settings/utils/billing/transactions/format-money"
import { getTransactionStatusMeta } from "@/features/settings/utils/billing/transactions/transaction-status"

function method(overrides: Partial<PaymentMethod> = {}): PaymentMethod {
  return {
    id: "pm-1",
    customerId: "cus-1",
    type: "",
    brand: "",
    last4: "",
    expiryMonth: 0,
    expiryYear: 0,
    paypalEmail: "",
    environment: "production",
    savedAt: null,
    ...overrides,
  }
}

describe("describeMethod", () => {
  it("prefers PayPal email subtitle", () => {
    expect(describeMethod(method({ type: "paypal", paypalEmail: "a@b.com" }))).toEqual({
      title: "PayPal",
      subtitle: "a@b.com",
    })
    expect(describeMethod(method({ type: "paypal" }))).toEqual({ title: "PayPal", subtitle: null })
  })

  it("labels UPI with Autopay subtitle", () => {
    expect(describeMethod(method({ type: "upi" }))).toEqual({ title: "UPI", subtitle: "UPI Autopay" })
  })

  it("formats cards with brand, last4 and expiry", () => {
    expect(
      describeMethod(
        method({ type: "card", brand: "visa", last4: "4242", expiryMonth: 3, expiryYear: 2031 }),
      ),
    ).toEqual({ title: "Visa •••• 4242", subtitle: "Expires 03/2031" })
  })

  it("formats card-like methods without brand/expiry", () => {
    expect(describeMethod(method({ type: "card" }))).toEqual({ title: "Card", subtitle: null })
    expect(describeMethod(method({ brand: "", last4: "0002" }))).toEqual({
      title: "Card •••• 0002",
      subtitle: null,
    })
    expect(
      describeMethod(method({ type: "card", brand: "amex", expiryMonth: 0, expiryYear: 2030 })),
    ).toEqual({ title: "Amex", subtitle: null })
  })

  it("humanizes known and unknown method types", () => {
    expect(describeMethod(method({ type: "google_pay" })).title).toBe("Google Pay")
    expect(describeMethod(method({ type: "apple_pay" })).title).toBe("Apple Pay")
    expect(describeMethod(method({ type: "some_new_method" })).title).toBe("Some New Method")
    expect(describeMethod(method({ type: "" }))).toEqual({ title: "Payment method", subtitle: null })
    expect(describeMethod(method({ type: "unknown_type", paypalEmail: "x@y.com" }))).toEqual({
      title: "Unknown Type",
      subtitle: "x@y.com",
    })
  })
})

describe("paymentMethodSignature", () => {
  it("joins id and savedAt", () => {
    expect(paymentMethodSignature(method())).toBe("pm-1|")
    expect(paymentMethodSignature(method({ savedAt: "2030-01-01" }))).toBe("pm-1|2030-01-01")
  })
})

function address(overrides: Partial<BillingAddress> = {}): BillingAddress {
  return {
    addressId: "addr-1",
    countryCode: "US",
    firstLine: "",
    secondLine: "",
    region: "",
    city: "",
    postalCode: "",
    description: "",
    status: "",
    ...overrides,
  }
}

describe("formatPaymentAddress", () => {
  it("formats a full address onto lines", () => {
    expect(
      formatPaymentAddress(
        address({
          firstLine: " 1 Main St ",
          secondLine: "Apt 4",
          city: "Springfield",
          region: "IL",
          postalCode: "62701",
          countryCode: "us",
        }),
      ),
    ).toEqual(["1 Main St", "Apt 4", "Springfield, IL 62701, United States"])
  })

  it("omits empty parts and handles postal-only locality", () => {
    expect(formatPaymentAddress(address())).toEqual(["United States"])
    expect(formatPaymentAddress(address({ postalCode: "12345", countryCode: "" }))).toEqual(["12345"])
    expect(formatPaymentAddress(address({ city: "Paris", countryCode: "FR" }))).toEqual([
      "Paris, France",
    ])
  })

  it("falls back to the uppercased code for invalid country codes", () => {
    expect(formatPaymentAddress(address({ countryCode: "zz" }))).toEqual(["Unknown Region"])
    expect(formatPaymentAddress(address({ countryCode: "x1" }))).toEqual(["X1"])
    expect(formatPaymentAddress(address({ countryCode: "  " }))).toEqual([])
  })
})

describe("paddle countries", () => {
  it("knows supported and unsupported codes (case-sensitive)", () => {
    expect(isPaddleSupportedCountryCode("US")).toBe(true)
    expect(isPaddleSupportedCountryCode("RU")).toBe(false)
    expect(isPaddleSupportedCountryCode("us")).toBe(false)
    expect(isPaddleSupportedCountryCode("")).toBe(false)
  })

  it("exposes sorted options with labels", () => {
    const labels = PADDLE_COUNTRY_OPTIONS.map((option) => option.label)
    expect(labels).toEqual([...labels].sort((a, b) => a.localeCompare(b)))
    expect(PADDLE_COUNTRY_OPTIONS.find((option) => option.code === "US")?.label).toBe(
      "United States",
    )
  })

  it("finds options by exact code", () => {
    expect(paddleCountryOptionForCode("IN")?.label).toBe("India")
    expect(paddleCountryOptionForCode("RU")).toBeNull()
  })

  it("searches by code, prefix and substring with ranking and limit", () => {
    expect(searchPaddleCountries("")).toEqual([])
    expect(searchPaddleCountries("   ")).toEqual([])
    expect(searchPaddleCountries("US")[0]?.code).toBe("US")
    expect(searchPaddleCountries("ind")[0]?.code).toBe("IN")
    expect(searchPaddleCountries("india")[0]?.code).toBe("IN")
    expect(searchPaddleCountries("stan").map((option) => option.code)).toContain("KZ")
    expect(searchPaddleCountries("a", 2)).toHaveLength(2)
    expect(searchPaddleCountries("a")).toHaveLength(3)
    expect(searchPaddleCountries("zzzzzz")).toEqual([])
  })

  it("matches country names ignoring case and accents", () => {
    const results = searchPaddleCountries("CÔTE")
    expect(results.length).toBeGreaterThan(0)
  })
})

describe("formatMoney", () => {
  it("formats with a currency code", () => {
    expect(formatMoney(123456, "USD")).toBe("$1,234.56")
    expect(formatMoney(100, "usd")).toBe("$1.00")
  })

  it("formats plainly without a currency", () => {
    expect(formatMoney(1234, "")).toBe("12.34")
    expect(formatMoney(1234, "  ")).toBe("12.34")
  })

  it("falls back for invalid currency codes", () => {
    expect(formatMoney(500, "NOPE")).toBe("NOPE 5.00")
  })
})

describe("getTransactionStatusMeta", () => {
  it.each([
    ["billed", "Billed", "brandSoft"],
    ["paid", "Paid", "success"],
    ["pending", "Pending", "secondary"],
    ["completed", "Completed", "success"],
    ["past_due", "Past due", "destructive"],
    ["canceled", "Canceled", "outline"],
    ["voided", "Voided", "outline"],
    ["draft", "Draft", "secondary"],
    ["ready", "Ready", "secondary"],
  ] as const)("maps %s", (status, label, variant) => {
    expect(getTransactionStatusMeta(status)).toEqual({ label, variant })
  })

  it("is case-insensitive and humanizes unknown statuses", () => {
    expect(getTransactionStatusMeta("PAID").label).toBe("Paid")
    expect(getTransactionStatusMeta("charge_back")).toEqual({ label: "Charge Back", variant: "outline" })
    expect(getTransactionStatusMeta("")).toEqual({ label: "Unknown", variant: "outline" })
  })
})
