// @vitest-environment node
import { beforeEach, describe, expect, it, vi } from "vitest"

import { GET as paymentMethodsGet, POST as paymentMethodsPost } from "@/app/api/payment-methods/route"
import { PATCH as addressPatch } from "@/app/api/subscription/address/route"
import { POST as managePost } from "@/app/api/subscription/manage/route"
import { GET as subscriptionGet } from "@/app/api/subscription/route"
import {
  cancelSubscription,
  getSubscription,
  getUpdatePaymentMethodTransaction,
  listPaymentMethods,
  pauseSubscription,
  removeScheduledChange,
  resumeSubscription,
  updatePaymentAddress,
} from "@/lib/users/client"
import { UsersServiceError } from "@/lib/users/errors"
import { makeRequest } from "@/__tests__/support/api-request"

const mocks = vi.hoisted(() => ({
  getToken: vi.fn(async () => ({ sessionId: "sess-1" })),
  logWarn: vi.fn(),
}))

vi.mock("next-auth/jwt", () => ({ getToken: mocks.getToken }))

vi.mock("@/lib/users/client", () => ({
  listPaymentMethods: vi.fn(),
  getUpdatePaymentMethodTransaction: vi.fn(),
  getSubscription: vi.fn(),
  updatePaymentAddress: vi.fn(),
  cancelSubscription: vi.fn(),
  pauseSubscription: vi.fn(),
  resumeSubscription: vi.fn(),
  removeScheduledChange: vi.fn(),
}))

vi.mock("@/lib/observability/logger", () => ({
  getLogger: () => ({ error: vi.fn(), warn: mocks.logWarn, debug: vi.fn(), info: vi.fn() }),
}))

vi.mock("@/lib/config/public-env", () => ({
  publicEnv: { paddle: { environment: "sandbox" } },
}))

const subscription = { id: "sub-1", status: "active" }
const fns = [
  listPaymentMethods,
  getUpdatePaymentMethodTransaction,
  getSubscription,
  updatePaymentAddress,
  cancelSubscription,
  pauseSubscription,
  resumeSubscription,
  removeScheduledChange,
]

beforeEach(() => {
  for (const fn of fns) vi.mocked(fn).mockReset()
  mocks.logWarn.mockClear()
  mocks.getToken.mockResolvedValue({ sessionId: "sess-1" })
})

describe("payment methods routes", () => {
  it("GET lists methods for the paddle environment", async () => {
    vi.mocked(listPaymentMethods).mockResolvedValue([{ id: "pm1" }] as never)
    const res = await paymentMethodsGet(makeRequest("http://localhost/api/payment-methods"))
    await expect(res.json()).resolves.toEqual({ paymentMethods: [{ id: "pm1" }] })
    expect(listPaymentMethods).toHaveBeenCalledWith("sess-1", "sandbox")
  })

  it("POST returns the transaction id, 502 when empty", async () => {
    vi.mocked(getUpdatePaymentMethodTransaction).mockResolvedValueOnce("tx-1")
    const res = await paymentMethodsPost(makeRequest("http://localhost/api/payment-methods", { method: "POST" }))
    await expect(res.json()).resolves.toEqual({ transactionId: "tx-1" })

    vi.mocked(getUpdatePaymentMethodTransaction).mockResolvedValueOnce("")
    const res2 = await paymentMethodsPost(makeRequest("http://localhost/api/payment-methods", { method: "POST" }))
    expect(res2.status).toBe(502)
    expect(mocks.logWarn).toHaveBeenCalled()
  })
})

describe("subscription routes", () => {
  it("GET returns the subscription (possibly null)", async () => {
    vi.mocked(getSubscription).mockResolvedValue(subscription as never)
    const res = await subscriptionGet(makeRequest("http://localhost/api/subscription"))
    await expect(res.json()).resolves.toEqual({ subscription })

    vi.mocked(getSubscription).mockResolvedValueOnce(null)
    const res2 = await subscriptionGet(makeRequest("http://localhost/api/subscription"))
    await expect(res2.json()).resolves.toEqual({ subscription: null })
  })

  it("PATCH address rejects invalid JSON with 400", async () => {
    const res = await addressPatch(
      makeRequest("http://localhost/api/subscription/address", { method: "PATCH", body: "junk" }),
    )
    expect(res.status).toBe(400)
    await expect(res.json()).resolves.toEqual({ error: "invalid_argument" })
    expect(updatePaymentAddress).not.toHaveBeenCalled()
  })

  it("PATCH address validates before auth and maps invalid_argument", async () => {
    const bad = await addressPatch(
      makeRequest("http://localhost/api/subscription/address", {
        method: "PATCH",
        body: { firstLine: "1", secondLine: "", city: "C", region: "R", postalCode: "P", countryCode: "RU" },
      }),
    )
    expect(bad.status).toBe(400)
    expect(updatePaymentAddress).not.toHaveBeenCalled()

    const good = {
      firstLine: "1 Main",
      secondLine: "",
      city: "Springfield",
      region: "IL",
      postalCode: "62701",
      countryCode: "us",
    }
    vi.mocked(updatePaymentAddress).mockResolvedValueOnce(subscription as never)
    const res = await addressPatch(makeRequest("http://localhost/api/subscription/address", { method: "PATCH", body: good }))
    expect(res.status).toBe(200)
    expect(updatePaymentAddress).toHaveBeenCalledWith("sess-1", { ...good, countryCode: "US" })

    vi.mocked(updatePaymentAddress).mockRejectedValueOnce(new UsersServiceError("invalid_argument", "bad"))
    const res2 = await addressPatch(makeRequest("http://localhost/api/subscription/address", { method: "PATCH", body: good }))
    expect(res2.status).toBe(400)

    vi.mocked(updatePaymentAddress).mockRejectedValueOnce(new UsersServiceError("internal", "boom"))
    const res3 = await addressPatch(makeRequest("http://localhost/api/subscription/address", { method: "PATCH", body: good }))
    expect(res3.status).toBe(502)
  })

  it.each([
    ["cancel", { action: "cancel", effectiveFrom: "immediately" }, cancelSubscription],
    ["pause", { action: "pause", effectiveFrom: "next_billing_period" }, pauseSubscription],
    ["removeScheduledChange", { action: "removeScheduledChange" }, removeScheduledChange],
  ] as const)("POST manage dispatches %s", async (_label, body, fn) => {
    vi.mocked(fn as unknown as typeof cancelSubscription).mockResolvedValue(subscription as never)
    const res = await managePost(makeRequest("http://localhost/api/subscription/manage", { method: "POST", body }))
    expect(res.status).toBe(200)
    await expect(res.json()).resolves.toEqual({ subscription })
    if (fn === removeScheduledChange) {
      expect(fn).toHaveBeenCalledWith("sess-1")
    } else {
      expect(fn).toHaveBeenCalledWith("sess-1", body)
    }
  })

  it("POST manage dispatches resume immediately and by date", async () => {
    vi.mocked(resumeSubscription).mockResolvedValue(subscription as never)
    const res = await managePost(
      makeRequest("http://localhost/api/subscription/manage", {
        method: "POST",
        body: { action: "resume", immediately: true },
      }),
    )
    expect(res.status).toBe(200)
    expect(resumeSubscription).toHaveBeenCalledWith("sess-1", { immediately: true })

    const at = new Date(Date.now() + 86_400_000).toISOString()
    await managePost(
      makeRequest("http://localhost/api/subscription/manage", {
        method: "POST",
        body: { action: "resume", immediately: false, at },
      }),
    )
    expect(resumeSubscription).toHaveBeenLastCalledWith("sess-1", { at })
  })

  it("POST manage rejects invalid input with 400", async () => {
    const res = await managePost(
      makeRequest("http://localhost/api/subscription/manage", { method: "POST", body: { action: "nope" } }),
    )
    expect(res.status).toBe(400)
    await expect(res.json()).resolves.toEqual({ error: "invalid_argument" })

    const badJson = await managePost(
      makeRequest("http://localhost/api/subscription/manage", { method: "POST", body: "junk" }),
    )
    expect(badJson.status).toBe(400)
  })

  it.each([
    ["invalid_argument", 400, "invalid_argument"],
    ["failed_precondition", 409, "failed_precondition"],
  ] as const)("POST manage maps %s to %s", async (code, status, error) => {
    vi.mocked(cancelSubscription).mockRejectedValue(new UsersServiceError(code, "x"))
    const res = await managePost(
      makeRequest("http://localhost/api/subscription/manage", {
        method: "POST",
        body: { action: "cancel", effectiveFrom: "immediately" },
      }),
    )
    expect(res.status).toBe(status)
    await expect(res.json()).resolves.toEqual({ error })
  })
})
