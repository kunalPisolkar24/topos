// @vitest-environment node
import { beforeEach, describe, expect, it, vi } from "vitest"

import { clientInfoFromRequest } from "@/features/auth/services/client-info"
import { fail, linkErrorKey, oauthServiceFailure, serviceFailure } from "@/features/auth/services/errors"
import { validateUsersSession } from "@/features/auth/services/session"
import { UsersServiceError } from "@/lib/users/errors"

const mocks = vi.hoisted(() => ({
  logError: vi.fn(),
  logWarn: vi.fn(),
  recordAuthFailure: vi.fn(),
  getMe: vi.fn(),
}))

vi.mock("next-auth", () => ({
  CredentialsSignin: class CredentialsSignin extends Error {
    constructor(message?: string) {
      super(message)
      this.name = "CredentialsSignin"
    }
  },
}))

vi.mock("@/lib/observability/logger", () => ({
  getLogger: () => ({ error: mocks.logError, warn: mocks.logWarn, info: vi.fn() }),
}))

vi.mock("@/lib/observability/observability", () => ({
  getTelemetry: () => ({ recordAuthFailure: mocks.recordAuthFailure }),
}))

vi.mock("@/lib/users/client", () => ({ getMe: mocks.getMe }))

function failureCode(fn: () => unknown): string {
  try {
    fn()
  } catch (error) {
    return (error as { code?: string }).code ?? ""
  }
  throw new Error("expected function to throw")
}

describe("fail", () => {
  beforeEach(() => mocks.recordAuthFailure.mockClear())

  it("throws a CredentialsSignin carrying the code and records telemetry", () => {
    expect(failureCode(() => fail("captcha_failed"))).toBe("captcha_failed")
    expect(mocks.recordAuthFailure).toHaveBeenCalledWith("captcha_failed")
    try {
      fail("email_taken")
    } catch (error) {
      expect((error as Error).message).toContain("authentication failed: email_taken")
      expect(error).toBeInstanceOf(Error)
    }
  })
})

describe("serviceFailure", () => {
  beforeEach(() => {
    mocks.logError.mockClear()
    mocks.recordAuthFailure.mockClear()
  })

  it("maps registration already_exists to email_taken", () => {
    expect(failureCode(() => serviceFailure(new UsersServiceError("already_exists", "dup"), true))).toBe(
      "email_taken",
    )
  })

  it.each(["unauthenticated", "invalid_argument"])("maps login %s to invalid_credentials", (code) => {
    expect(failureCode(() => serviceFailure(new UsersServiceError(code, "bad"), false))).toBe(
      "invalid_credentials",
    )
  })

  it("does not apply the other flow's mapping", () => {
    expect(failureCode(() => serviceFailure(new UsersServiceError("already_exists", "dup"), false))).toBe(
      "service_unavailable",
    )
    expect(failureCode(() => serviceFailure(new UsersServiceError("unauthenticated", "bad"), true))).toBe(
      "service_unavailable",
    )
  })

  it("falls back to service_unavailable and logs for unknown errors", () => {
    expect(failureCode(() => serviceFailure(new UsersServiceError("internal", "boom"), false))).toBe(
      "service_unavailable",
    )
    expect(mocks.logError).toHaveBeenCalled()
    expect(failureCode(() => serviceFailure(new Error("boom"), false))).toBe("service_unavailable")
  })
})

describe("oauthServiceFailure", () => {
  it.each([
    ["verification_failed", "verification_failed"],
    ["unauthenticated", "verification_failed"],
    ["email_mismatch", "email_mismatch"],
    ["email_unverified", "email_unverified"],
    ["failed_precondition", "email_unverified"],
    ["provider_linked", "provider_linked"],
    ["already_exists", "provider_linked"],
  ] as const)("maps %s to %s", (oauthError, expected) => {
    expect(failureCode(() => oauthServiceFailure(new UsersServiceError("internal", "x", oauthError)))).toBe(
      expected,
    )
  })

  it("falls back to the service code when no oauth error is present", () => {
    expect(failureCode(() => oauthServiceFailure(new UsersServiceError("email_mismatch", "x")))).toBe(
      "email_mismatch",
    )
  })

  it.each([new UsersServiceError("internal", "x"), new Error("boom")])(
    "maps unmapped failures to service_unavailable (%s)",
    (error) => {
      expect(failureCode(() => oauthServiceFailure(error))).toBe("service_unavailable")
    },
  )
})

describe("linkErrorKey", () => {
  beforeEach(() => {
    mocks.logError.mockClear()
    mocks.recordAuthFailure.mockClear()
  })

  it.each([
    ["verification_failed", "verification_failed"],
    ["unauthenticated", "session_expired"],
    ["email_mismatch", "email_mismatch"],
    ["email_unverified", "email_unverified"],
    ["failed_precondition", "email_unverified"],
    ["provider_linked", "provider_linked"],
    ["already_exists", "provider_linked"],
    ["invalid_argument", "invalid_argument"],
  ] as const)("maps %s to %s", (oauthError, expected) => {
    expect(linkErrorKey(new UsersServiceError("internal", "x", oauthError))).toBe(expected)
    expect(mocks.recordAuthFailure).toHaveBeenCalledWith(expected)
  })

  it("falls back to code, then service_unavailable", () => {
    expect(linkErrorKey(new UsersServiceError("unauthenticated", "x"))).toBe("session_expired")
    expect(linkErrorKey(new UsersServiceError("internal", "x"))).toBe("service_unavailable")
    expect(linkErrorKey(new Error("boom"))).toBe("service_unavailable")
    expect(mocks.logError).toHaveBeenCalled()
  })
})

describe("validateUsersSession", () => {
  beforeEach(() => mocks.getMe.mockReset())

  it("delegates to getMe", async () => {
    mocks.getMe.mockResolvedValue({ id: "u1" })
    await expect(validateUsersSession("sess-1")).resolves.toBeUndefined()
    expect(mocks.getMe).toHaveBeenCalledWith("sess-1")
  })

  it("propagates getMe failures", async () => {
    const failure = new UsersServiceError("unauthenticated", "expired")
    mocks.getMe.mockRejectedValueOnce(failure)
    let caught: unknown
    try {
      await validateUsersSession("sess-1")
    } catch (error) {
      caught = error
    }
    expect(caught).toBe(failure)
  })
})

describe("clientInfoFromRequest", () => {
  it("returns undefined for missing or malformed requests", () => {
    expect(clientInfoFromRequest(undefined)).toBeUndefined()
    expect(clientInfoFromRequest(null)).toBeUndefined()
    expect(clientInfoFromRequest("req")).toBeUndefined()
    expect(clientInfoFromRequest({})).toBeUndefined()
    expect(clientInfoFromRequest({ headers: {} })).toBeUndefined()
  })

  it("prefers x-client-ip over forwarded headers", () => {
    const request = {
      headers: new Headers({
        "x-client-ip": "9.9.9.9",
        "x-forwarded-for": "1.1.1.1, 2.2.2.2",
        "user-agent": "UA/1",
      }),
    }
    expect(clientInfoFromRequest(request)).toEqual({ ipAddress: "9.9.9.9", userAgent: "UA/1" })
  })

  it("uses the first forwarded hop, then x-real-ip, then UA only", () => {
    expect(
      clientInfoFromRequest({ headers: { "x-forwarded-for": " 1.1.1.1 , 2.2.2.2" } }),
    ).toMatchObject({ ipAddress: "1.1.1.1" })
    expect(clientInfoFromRequest({ headers: { "x-real-ip": "3.3.3.3" } })).toMatchObject({
      ipAddress: "3.3.3.3",
    })
    expect(clientInfoFromRequest({ headers: { "user-agent": "UA/2" } })).toEqual({
      ipAddress: undefined,
      userAgent: "UA/2",
    })
  })
})
