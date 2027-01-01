// @vitest-environment node
import { describe, expect, it } from "vitest"

import { clientHeaders } from "@/lib/users/utils/client-headers"
import { oauthBody } from "@/lib/users/utils/oauth-body"
import { toBillingAddress } from "@/lib/users/utils/to-billing-address"
import { toChatSummary } from "@/lib/users/utils/to-chat-summary"
import { toCount } from "@/lib/users/utils/to-count"
import { toLinkedAccount } from "@/lib/users/utils/to-linked-account"
import { toLinkedAccounts } from "@/lib/users/utils/to-linked-accounts"
import { toPaymentMethods } from "@/lib/users/utils/to-payment-methods"
import { toSubscription } from "@/lib/users/utils/to-subscription"
import { toTransactions } from "@/lib/users/utils/to-transactions"
import { unauthorized } from "@/lib/users/utils/unauthorized"

describe("clientHeaders", () => {
  it("includes only the present fields", () => {
    expect(clientHeaders()).toEqual({})
    expect(clientHeaders({})).toEqual({})
    expect(clientHeaders({ ipAddress: "1.1.1.1" })).toEqual({ "X-Client-IP": "1.1.1.1" })
    expect(clientHeaders({ userAgent: "UA" })).toEqual({ "X-Client-User-Agent": "UA" })
    expect(clientHeaders({ ipAddress: "1.1.1.1", userAgent: "UA" })).toEqual({
      "X-Client-IP": "1.1.1.1",
      "X-Client-User-Agent": "UA",
    })
  })
})

describe("oauthBody", () => {
  it("maps provider enums and token fields", () => {
    expect(oauthBody({ provider: "google", idToken: "t" })).toEqual({
      provider: "OAUTH_PROVIDER_GOOGLE",
      idToken: "t",
    })
    expect(oauthBody({ provider: "github", accessToken: "t" })).toEqual({
      provider: "OAUTH_PROVIDER_GITHUB",
      accessToken: "t",
    })
  })
})

describe("toCount", () => {
  it.each([
    [undefined, 0],
    [0, 0],
    [7, 7],
    ["42", 42],
    ["abc", 0],
    [Number.NaN, 0],
    [Number.POSITIVE_INFINITY, 0],
  ] as const)("maps %j to %s", (value, expected) => {
    expect(toCount(value)).toBe(expected)
  })
})

describe("toChatSummary", () => {
  it("defaults id/title/updatedAt", () => {
    expect(toChatSummary({})).toEqual({ id: "", title: "New chat", updatedAt: null })
    expect(toChatSummary({ id: "1", title: "  ", updatedAt: "now" })).toEqual({
      id: "1",
      title: "New chat",
      updatedAt: "now",
    })
    expect(toChatSummary({ id: "1", title: "Hello" }).title).toBe("Hello")
  })
})

describe("toBillingAddress", () => {
  it("defaults every absent field to empty string", () => {
    expect(toBillingAddress({})).toEqual({
      addressId: "",
      countryCode: "",
      firstLine: "",
      secondLine: "",
      region: "",
      city: "",
      postalCode: "",
      description: "",
      status: "",
    })
    expect(toBillingAddress({ addressId: "a", city: "Pune" }).city).toBe("Pune")
  })
})

describe("toLinkedAccount(s)", () => {
  it("maps known providers and drops unknown ones", () => {
    expect(toLinkedAccount({ provider: "OAUTH_PROVIDER_GOOGLE", providerEmail: "a@b.c" })).toEqual({
      provider: "google",
      providerEmail: "a@b.c",
      connectedAt: null,
    })
    expect(toLinkedAccount({ provider: "OAUTH_PROVIDER_GITHUB", connectedAt: "then" })).toEqual({
      provider: "github",
      providerEmail: "",
      connectedAt: "then",
    })
    expect(toLinkedAccount({ provider: "OAUTH_PROVIDER_APPLE" })).toBeNull()
    expect(toLinkedAccount({})).toBeNull()
  })

  it("filters nulls and tolerates a missing list", () => {
    expect(toLinkedAccounts({})).toEqual([])
    expect(
      toLinkedAccounts({
        accounts: [{ provider: "OAUTH_PROVIDER_GOOGLE" }, { provider: "nope" }],
      }),
    ).toHaveLength(1)
  })
})

describe("toPaymentMethods", () => {
  it("defaults wire fields, coerces counts, nulls empty savedAt", () => {
    expect(toPaymentMethods({})).toEqual([])
    expect(
      toPaymentMethods({
        paymentMethods: [
          {},
          {
            id: "pm1",
            expiryMonth: "3",
            expiryYear: 2031,
            savedAt: "2030-01-01",
          },
        ],
      }),
    ).toEqual([
      {
        id: "",
        customerId: "",
        type: "",
        brand: "",
        last4: "",
        expiryMonth: 0,
        expiryYear: 0,
        paypalEmail: "",
        environment: "",
        savedAt: null,
      },
      expect.objectContaining({ id: "pm1", expiryMonth: 3, expiryYear: 2031, savedAt: "2030-01-01" }),
    ])
  })
})

describe("toSubscription", () => {
  it("maps empty strings to null and defaults ids to empty", () => {
    const sub = toSubscription({ id: "s1", status: "active", currentPeriodEnd: "", address: {} })
    expect(sub.id).toBe("s1")
    expect(sub.currentPeriodEnd).toBeNull()
    expect(sub.currentPeriodStart).toBeNull()
    expect(sub.address).toMatchObject({ addressId: "", countryCode: "" })
  })

  it("keeps dates and a null address", () => {
    const sub = toSubscription({ currentPeriodEnd: "2030-01-01" })
    expect(sub.currentPeriodEnd).toBe("2030-01-01")
    expect(sub.address).toBeNull()
    expect(sub.currencyCode).toBe("")
  })
})

describe("toTransactions", () => {
  it("defaults and coerces a full list response", () => {
    expect(toTransactions({})).toEqual({ transactions: [], totalCount: 0, offset: 0, pageSize: 0 })
    const result = toTransactions({
      totalCount: "12",
      offset: 5,
      pageSize: "10",
      transactions: [{ id: "t1", totalMinor: "2599", billedAt: "2030-01-01", invoiceAvailable: true }],
    })
    expect(result).toMatchObject({ totalCount: 12, offset: 5, pageSize: 10 })
    expect(result.transactions[0]).toMatchObject({
      id: "t1",
      totalMinor: 2599,
      billedAt: "2030-01-01",
      invoiceAvailable: true,
      status: "",
      subtotalMinor: 0,
    })
    expect(toTransactions({ transactions: [{ billedAt: "" }] }).transactions[0]?.billedAt).toBeNull()
  })
})

describe("unauthorized", () => {
  it("returns a 401 JSON response", async () => {
    const response = unauthorized()
    expect(response.status).toBe(401)
    await expect(response.json()).resolves.toEqual({ error: "Unauthorized" })
  })
})
