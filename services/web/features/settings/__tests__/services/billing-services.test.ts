import { QueryClient } from "@tanstack/react-query"
import { beforeEach, describe, expect, it, vi } from "vitest"

import { updatePaymentAddress } from "@/features/settings/services/billing/payment-address"
import { activateUpdatedPaymentMethod } from "@/features/settings/services/billing/payment-method-activation"
import {
  createPaymentMethodUpdateTransaction,
  fetchPaymentMethods,
} from "@/features/settings/services/billing/payment-methods"
import { submitSubscriptionManagement } from "@/features/settings/services/billing/subscription-management"
import type { PaymentMethod } from "@/lib/users/types"

const mocks = vi.hoisted(() => ({
  fetchAuthedJson: vi.fn(),
  pollUntilEntitled: vi.fn(),
}))

vi.mock("@/features/settings/services/query-fetcher", () => ({
  fetchAuthedJson: mocks.fetchAuthedJson,
}))

vi.mock("@/features/upgrade/services/activation-polling", () => ({
  pollUntilEntitled: mocks.pollUntilEntitled,
}))

function paymentMethod(overrides: Partial<PaymentMethod> = {}): PaymentMethod {
  return {
    id: "pm-1",
    customerId: "cus-1",
    type: "card",
    brand: "visa",
    last4: "4242",
    expiryMonth: 1,
    expiryYear: 2030,
    paypalEmail: "",
    environment: "production",
    savedAt: "2030-01-01T00:00:00.000Z",
    ...overrides,
  }
}

describe("settings billing services", () => {
  let queryClient: QueryClient

  beforeEach(() => {
    mocks.fetchAuthedJson.mockReset()
    mocks.pollUntilEntitled.mockReset()
    queryClient = new QueryClient()
  })

  it("fetchPaymentMethods unwraps the response", async () => {
    mocks.fetchAuthedJson.mockResolvedValue({ paymentMethods: [paymentMethod()] })
    const methods = await fetchPaymentMethods(queryClient)
    expect(methods).toHaveLength(1)
    expect(mocks.fetchAuthedJson).toHaveBeenCalledWith("/api/payment-methods", queryClient)
  })

  it("createPaymentMethodUpdateTransaction returns the transaction id", async () => {
    mocks.fetchAuthedJson.mockResolvedValue({ transactionId: "tx-9" })
    await expect(createPaymentMethodUpdateTransaction(queryClient)).resolves.toBe("tx-9")
    expect(mocks.fetchAuthedJson).toHaveBeenCalledWith("/api/payment-methods", queryClient, { method: "POST" })
  })

  it("updatePaymentAddress PATCHes values and unwraps the subscription", async () => {
    const subscription = { id: "sub-1" }
    mocks.fetchAuthedJson.mockResolvedValue({ subscription })
    const values = {
      firstLine: "1 Main St",
      secondLine: "",
      city: "Springfield",
      region: "IL",
      postalCode: "62701",
      countryCode: "US",
    }
    await expect(updatePaymentAddress(queryClient, values)).resolves.toBe(subscription)
    expect(mocks.fetchAuthedJson).toHaveBeenCalledWith("/api/subscription/address", queryClient, {
      method: "PATCH",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(values),
    })
  })

  it("submitSubscriptionManagement POSTs the input and unwraps the subscription", async () => {
    const subscription = { id: "sub-2" }
    mocks.fetchAuthedJson.mockResolvedValue({ subscription })
    const input = { action: "cancel", effectiveFrom: "immediately" } as const
    await expect(submitSubscriptionManagement(queryClient, input)).resolves.toBe(subscription)
    expect(mocks.fetchAuthedJson).toHaveBeenCalledWith("/api/subscription/manage", queryClient, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(input),
    })
  })

  it("activateUpdatedPaymentMethod invalidates caches once the signature changes", async () => {
    mocks.pollUntilEntitled.mockImplementation(async (check: () => Promise<boolean>) => check())
    mocks.fetchAuthedJson.mockResolvedValue({ paymentMethods: [paymentMethod({ savedAt: "new" })] })
    const invalidate = vi.spyOn(queryClient, "invalidateQueries")
    await activateUpdatedPaymentMethod(queryClient, "pm-1|2030-01-01T00:00:00.000Z")
    expect(invalidate).toHaveBeenCalledWith({ queryKey: ["payment-methods"] })
    expect(invalidate).toHaveBeenCalledWith({ queryKey: ["subscription"] })
    expect(invalidate).toHaveBeenCalledWith({ queryKey: ["usage"] })
  })

  it("activateUpdatedPaymentMethod throws update-timeout when polling exhausts", async () => {
    mocks.pollUntilEntitled.mockResolvedValue(false)
    await expect(activateUpdatedPaymentMethod(queryClient, "sig")).rejects.toThrow("update-timeout")
  })

  it("activation check is false with no methods or an unchanged signature", async () => {
    mocks.pollUntilEntitled.mockImplementation(async (check: () => Promise<boolean>) => check())
    mocks.fetchAuthedJson.mockResolvedValue({ paymentMethods: [] })
    await expect(activateUpdatedPaymentMethod(queryClient, null)).rejects.toThrow("update-timeout")

    mocks.fetchAuthedJson.mockResolvedValue({ paymentMethods: [paymentMethod()] })
    await expect(
      activateUpdatedPaymentMethod(queryClient, "pm-1|2030-01-01T00:00:00.000Z"),
    ).rejects.toThrow("update-timeout")
  })
})
