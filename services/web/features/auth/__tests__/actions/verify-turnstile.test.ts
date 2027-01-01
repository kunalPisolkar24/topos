// @vitest-environment node
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"

import { verifyTurnstileAction } from "@/features/auth/actions/verify-turnstile"
import { jsonResponse } from "@/__tests__/support/test-utils"

const mocks = vi.hoisted(() => ({
  logError: vi.fn(),
  logWarn: vi.fn(),
  recordAuthFailure: vi.fn(),
}))

vi.mock("@/lib/config/env", () => ({
  env: { turnstile: { secretKey: "test-secret" } },
}))

vi.mock("@/lib/observability/logger", () => ({
  getLogger: () => ({ error: mocks.logError, warn: mocks.logWarn, info: vi.fn() }),
}))

vi.mock("@/lib/observability/observability", () => ({
  getTelemetry: () => ({ recordAuthFailure: mocks.recordAuthFailure }),
}))

const fetchMock = vi.fn()

describe("verifyTurnstileAction", () => {
  beforeEach(() => {
    vi.stubGlobal("fetch", fetchMock)
    fetchMock.mockReset()
    mocks.logError.mockClear()
    mocks.logWarn.mockClear()
    mocks.recordAuthFailure.mockClear()
  })

  afterEach(() => vi.unstubAllGlobals())

  it("short-circuits invalid tokens without calling siteverify", async () => {
    await expect(verifyTurnstileAction("")).resolves.toEqual({ verified: false })
    await expect(verifyTurnstileAction("a".repeat(4097))).resolves.toEqual({ verified: false })
    expect(fetchMock).not.toHaveBeenCalled()
  })

  it("posts secret + token as form data and returns verified on success", async () => {
    fetchMock.mockResolvedValue(jsonResponse({ success: true }))
    await expect(verifyTurnstileAction("tok-1")).resolves.toEqual({ verified: true })
    const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect(url).toBe("https://challenges.cloudflare.com/turnstile/v0/siteverify")
    expect(init.method).toBe("POST")
    const body = init.body as FormData
    expect(body.get("secret")).toBe("test-secret")
    expect(body.get("response")).toBe("tok-1")
    expect(init.signal).toBeDefined()
  })

  it("records turnstile_rejected and returns false when siteverify refuses", async () => {
    fetchMock.mockResolvedValue(jsonResponse({ success: false, "error-codes": ["invalid-input-response"] }))
    await expect(verifyTurnstileAction("tok")).resolves.toEqual({ verified: false })
    expect(mocks.logWarn).toHaveBeenCalled()
    expect(mocks.recordAuthFailure).toHaveBeenCalledWith("turnstile_rejected")
  })

  it("tolerates a refusal without error-codes", async () => {
    fetchMock.mockResolvedValue(jsonResponse({ success: false }))
    await expect(verifyTurnstileAction("tok")).resolves.toEqual({ verified: false })
    expect(mocks.logWarn).toHaveBeenCalledWith({ errorCodes: [] }, expect.any(String))
  })

  it("records turnstile_unavailable on non-OK responses and network failures", async () => {
    fetchMock.mockResolvedValue(jsonResponse({}, { status: 503 }))
    await expect(verifyTurnstileAction("tok")).resolves.toEqual({ verified: false })
    expect(mocks.recordAuthFailure).toHaveBeenCalledWith("turnstile_unavailable")

    fetchMock.mockRejectedValue(new Error("down"))
    await expect(verifyTurnstileAction("tok")).resolves.toEqual({ verified: false })
    expect(mocks.logError).toHaveBeenCalled()
  })
})
