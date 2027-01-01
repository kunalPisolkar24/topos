// @vitest-environment node
import { getToken } from "next-auth/jwt"
import { beforeEach, describe, expect, it, vi } from "vitest"

import { UsersServiceError } from "@/lib/users/errors"
import { encodeLinkIntent, isProvider, readLinkIntent } from "@/lib/users/link-intent"
import { withAuth } from "@/lib/users/session"

const mocks = vi.hoisted(() => ({
  getToken: vi.fn(),
  logWarn: vi.fn(),
  logError: vi.fn(),
}))

vi.mock("next-auth/jwt", () => ({ getToken: mocks.getToken }))

vi.mock("@/lib/observability/logger", () => ({
  getLogger: () => ({ warn: mocks.logWarn, error: mocks.logError, info: vi.fn(), debug: vi.fn() }),
}))

describe("link intent", () => {
  it("isProvider accepts only google/github", () => {
    expect(isProvider("google")).toBe(true)
    expect(isProvider("github")).toBe(true)
    expect(isProvider("apple")).toBe(false)
    expect(isProvider(null)).toBe(false)
    expect(isProvider("")).toBe(false)
  })

  it("round-trips encode -> read within the expiry window", () => {
    const cookie = `other=1; detectai-oauth-link=${encodeLinkIntent("google", 1000)}; x=y`
    expect(readLinkIntent(cookie, 1200)).toBe("google")
    expect(readLinkIntent(cookie, 1599)).toBe("google")
    expect(readLinkIntent(cookie, 1600)).toBeNull()
    expect(readLinkIntent(cookie, 2000)).toBeNull()
  })

  it.each([
    undefined,
    null,
    "",
    "other=1",
    "detectai-oauth-link=",
    "detectai-oauth-link=apple.9999999999",
    "detectai-oauth-link=google.not-a-number",
    "detectai-oauth-link=google",
    "detectai-oauth-link=.9999999999",
  ])("rejects %j", (cookie) => {
    expect(readLinkIntent(cookie as string | null | undefined, 1000)).toBeNull()
  })

  it("decodes URL-encoded values and defaults `now` to the current time", () => {
    const future = Math.floor(Date.now() / 1000) + 600
    expect(readLinkIntent(`detectai-oauth-link=github.${future}`)).toBe("github")
    expect(encodeLinkIntent("github", 0)).toBe("github.600")
  })
})

function fakeRequest(): Request {
  return new Request("http://localhost/api/x")
}

describe("withAuth", () => {
  beforeEach(() => {
    mocks.getToken.mockReset()
    mocks.logWarn.mockClear()
    mocks.logError.mockClear()
  })

  it("returns 401 without calling the handler when there is no usable session", async () => {
    const handler = vi.fn(async () => new Response("ok"))
    mocks.getToken.mockResolvedValue(null)
    const res1 = await withAuth(fakeRequest(), handler)
    expect(res1.status).toBe(401)

    mocks.getToken.mockResolvedValue({ sessionId: 42 })
    const res2 = await withAuth(fakeRequest(), handler)
    expect(res2.status).toBe(401)
    expect(handler).not.toHaveBeenCalled()
    expect(mocks.getToken).toHaveBeenCalledWith({ req: expect.any(Request), secret: expect.any(String) })
  })

  it("passes the session id through on success", async () => {
    mocks.getToken.mockResolvedValue({ sessionId: "sess-7" })
    const handler = vi.fn(async (sessionId: string) => Response.json({ sessionId }))
    const response = await withAuth(fakeRequest(), handler)
    await expect(response.json()).resolves.toEqual({ sessionId: "sess-7" })
  })

  it("maps bare unauthenticated users errors to 401", async () => {
    mocks.getToken.mockResolvedValue({ sessionId: "sess-7" })
    const response = await withAuth(fakeRequest(), async () => {
      throw new UsersServiceError("unauthenticated", "expired")
    })
    expect(response.status).toBe(401)
  })

  it("lets onUsersError map other users errors (incl. oauth unauthenticated)", async () => {
    mocks.getToken.mockResolvedValue({ sessionId: "sess-7" })
    const mapped = Response.json({ error: "custom" }, { status: 418 })
    const response = await withAuth(
      fakeRequest(),
      async () => {
        throw new UsersServiceError("unauthenticated", "bad token", "verification_failed")
      },
      { onUsersError: (e) => (e.oauthError ? mapped : null) },
    )
    expect(response.status).toBe(418)
  })

  it("returns 502 for unmapped users errors and unreachable users service", async () => {
    mocks.getToken.mockResolvedValue({ sessionId: "sess-7" })
    const res1 = await withAuth(fakeRequest(), async () => {
      throw new UsersServiceError("internal", "boom")
    })
    expect(res1.status).toBe(502)
    await expect(res1.clone().json()).resolves.toEqual({ error: "Bad Gateway" })
    expect(mocks.logWarn).toHaveBeenCalled()

    const res2 = await withAuth(
      fakeRequest(),
      async () => {
        throw new TypeError("fetch failed")
      },
      { onUsersError: () => null },
    )
    expect(res2.status).toBe(502)
    expect(mocks.logError).toHaveBeenCalled()
  })

  it("rethrows unexpected errors", async () => {
    mocks.getToken.mockResolvedValue({ sessionId: "sess-7" })
    const failure = new RangeError("nope")
    let caught: unknown
    try {
      await withAuth(fakeRequest(), async () => {
        throw failure
      })
    } catch (error) {
      caught = error
    }
    expect(caught).toBe(failure)
  })

  it("getToken mock is wired", () => {
    expect(getToken).toBe(mocks.getToken)
  })
})
