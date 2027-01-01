// @vitest-environment node
import { beforeEach, describe, expect, it, vi } from "vitest"

import { GET } from "@/app/api/linked-accounts/link/route"
import { isRedirectError } from "@/app/api/utils/is-redirect-error"
import { makeRequest } from "@/__tests__/support/api-request"

const mocks = vi.hoisted(() => ({
  getToken: vi.fn(),
  signIn: vi.fn(),
  cookieSet: vi.fn(),
  logError: vi.fn(),
}))

vi.mock("next-auth/jwt", () => ({ getToken: mocks.getToken }))

vi.mock("@/auth", () => ({ signIn: mocks.signIn }))

vi.mock("next/headers", () => ({
  cookies: async () => ({ set: mocks.cookieSet }),
}))

vi.mock("@/lib/config/env", () => ({
  env: { auth: { secret: "test-auth-secret" } },
}))

vi.mock("@/lib/observability/logger", () => ({
  getLogger: () => ({ error: mocks.logError, warn: vi.fn(), debug: vi.fn(), info: vi.fn() }),
}))

beforeEach(() => {
  mocks.getToken.mockReset()
  mocks.signIn.mockReset()
  mocks.cookieSet.mockClear()
  mocks.logError.mockClear()
})

describe("isRedirectError", () => {
  it.each([
    null,
    undefined,
    "NEXT_REDIRECT",
    {},
    { digest: 42 },
    { digest: "OTHER_ERROR" },
    new Error("boom"),
  ])("returns false for %j", (value) => {
    expect(isRedirectError(value)).toBe(false)
  })

  it("recognizes NEXT_REDIRECT digests", () => {
    expect(isRedirectError({ digest: "NEXT_REDIRECT;replace;/settings;307;" })).toBe(true)
    expect(isRedirectError({ digest: "NEXT_REDIRECT" })).toBe(true)
  })
})

describe("GET /api/linked-accounts/link", () => {
  it.each(["http://localhost/api/linked-accounts/link", "http://localhost/api/linked-accounts/link?provider=apple"])(
    "redirects invalid providers to the settings error (%s)",
    async (url) => {
      const res = await GET(makeRequest(url))
      expect(res!.status).toBe(307)
      expect(res!.headers.get("location")).toContain("/settings?link_error=invalid_argument")
      expect(mocks.signIn).not.toHaveBeenCalled()
      expect(mocks.cookieSet).not.toHaveBeenCalled()
    },
  )

  it("redirects to login with a callback when unauthenticated", async () => {
    mocks.getToken.mockResolvedValue(null)
    const res = await GET(makeRequest("http://localhost/api/linked-accounts/link?provider=google"))
    expect(res!.headers.get("location")).toContain("/login")
    expect((res!.headers.get("location") ?? "")).toContain("callbackUrl=%2Fsettings")

    mocks.getToken.mockResolvedValue({ sessionId: 42 })
    const res2 = await GET(makeRequest("http://localhost/api/linked-accounts/link?provider=google"))
    expect(res2!.headers.get("location")).toContain("/login")
    expect(mocks.signIn).not.toHaveBeenCalled()
  })

  it("sets the intent cookie (secure on https) and starts the provider flow", async () => {
    mocks.getToken.mockResolvedValue({ sessionId: "sess-1" })
    mocks.signIn.mockResolvedValue(undefined)
    const res = await GET(makeRequest("https://detectai.example.com/api/linked-accounts/link?provider=github"))
    expect(res).toBeUndefined()
    expect(mocks.getToken).toHaveBeenCalledWith({ req: expect.anything(), secret: "test-auth-secret" })
    expect(mocks.cookieSet).toHaveBeenCalledWith(
      "detectai-oauth-link",
      expect.stringMatching(/^github\.\d+$/),
      expect.objectContaining({ httpOnly: true, sameSite: "lax", path: "/api/auth", maxAge: 600, secure: true }),
    )
    expect(mocks.signIn).toHaveBeenCalledWith("github", { redirectTo: "/settings" })
  })

  it("does not set the secure flag over http", async () => {
    mocks.getToken.mockResolvedValue({ sessionId: "sess-1" })
    mocks.signIn.mockResolvedValue(undefined)
    await GET(makeRequest("http://localhost/api/linked-accounts/link?provider=google"))
    expect(mocks.cookieSet).toHaveBeenCalledWith(
      "detectai-oauth-link",
      expect.any(String),
      expect.objectContaining({ secure: false }),
    )
  })

  it("rethrows redirect errors from signIn", async () => {
    mocks.getToken.mockResolvedValue({ sessionId: "sess-1" })
    const redirect = Object.assign(new Error("NEXT_REDIRECT"), { digest: "NEXT_REDIRECT;replace;/" })
    mocks.signIn.mockRejectedValue(redirect)
    let caught: unknown
    try {
      await GET(makeRequest("http://localhost/api/linked-accounts/link?provider=google"))
    } catch (error) {
      caught = error
    }
    expect(caught).toBe(redirect)
  })

  it("redirects to service_unavailable when signIn fails otherwise", async () => {
    mocks.getToken.mockResolvedValue({ sessionId: "sess-1" })
    mocks.signIn.mockRejectedValue(new Error("boom"))
    const res = await GET(makeRequest("http://localhost/api/linked-accounts/link?provider=google"))
    expect(res!.headers.get("location")).toContain("/settings?link_error=service_unavailable")
    expect(mocks.logError).toHaveBeenCalled()
  })
})
