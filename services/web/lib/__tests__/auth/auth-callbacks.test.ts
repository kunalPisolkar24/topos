// @vitest-environment node
import { beforeEach, describe, expect, it, vi } from "vitest"

import { createJwtCallback } from "@/lib/auth/callbacks/jwt"
import { sessionCallback } from "@/lib/auth/callbacks/session"
import { createSignInCallback } from "@/lib/auth/callbacks/sign-in"
import { authLogger } from "@/lib/auth/logger"
import { providers } from "@/lib/auth/providers"
import { validateUsersSessionIfDue } from "@/lib/auth/utils/validate-users-session-if-due"
import { UsersServiceError } from "@/lib/users/errors"
import { encodeLinkIntent } from "@/lib/users/link-intent"

const mocks = vi.hoisted(() => ({
  logError: vi.fn(),
  logWarn: vi.fn(),
  logDebug: vi.fn(),
  getToken: vi.fn(),
  authenticateOAuth: vi.fn(),
  linkOAuthAccount: vi.fn(),
  authenticate: vi.fn(),
  validateUsersSession: vi.fn(),
  credentialsConfig: null as null | { authorize: (credentials: never, request: never) => unknown },
  githubConfig: null as unknown,
  googleConfig: null as unknown,
}))

vi.mock("next-auth/jwt", () => ({ getToken: mocks.getToken }))

vi.mock("@/lib/observability/logger", () => ({
  getLogger: () => ({ error: mocks.logError, warn: mocks.logWarn, debug: mocks.logDebug, info: vi.fn() }),
}))

vi.mock("@/lib/config/env", () => ({
  env: {
    auth: {
      secret: "test-auth-secret",
      github: { id: "gh-id", secret: "gh-secret" },
      google: { id: "g-id", secret: "g-secret" },
    },
  },
}))

vi.mock("@/features/auth/services/oauth", () => ({
  authenticateOAuth: mocks.authenticateOAuth,
  linkOAuthAccount: mocks.linkOAuthAccount,
}))

vi.mock("@/features/auth/services/credentials", () => ({
  authenticate: mocks.authenticate,
}))

vi.mock("@/features/auth/services/session", () => ({
  validateUsersSession: mocks.validateUsersSession,
}))

vi.mock("next-auth/providers/credentials", () => ({
  default: (config: Record<string, unknown>) => {
    mocks.credentialsConfig = config as typeof mocks.credentialsConfig
    return { id: "credentials", ...config }
  },
}))

vi.mock("next-auth/providers/github", () => ({
  default: (config: Record<string, unknown>) => {
    mocks.githubConfig = config
    return { id: "github", ...config }
  },
}))

vi.mock("next-auth/providers/google", () => ({
  default: (config: Record<string, unknown>) => {
    mocks.googleConfig = config
    return { id: "google", ...config }
  },
}))

function fakeRequest(cookie?: string): never {
  return {
    headers: new Headers(cookie ? { cookie } : {}),
  } as never
}

const oauthUser = {
  id: "u1",
  email: "ada@example.com",
  name: "Ada Lovelace",
  image: "img.png",
  sessionId: "sess-oauth",
}

describe("sessionCallback", () => {
  it("copies token.sub onto session.user.id when present", () => {
    const session = { user: { id: "old", email: "a@b.c" } } as never
    const result = sessionCallback({ session, token: { sub: "user-9" } } as never)
    expect((result as { user: { id: string } }).user.id).toBe("user-9")
  })

  it("leaves the session untouched without user or sub", () => {
    const noUser = { user: undefined }
    expect(sessionCallback({ session: noUser, token: { sub: "x" } } as never)).toBe(noUser)
    const noSub = { user: { id: "keep" } }
    expect(sessionCallback({ session: noSub, token: {} } as never)).toBe(noSub)
  })
})

describe("validateUsersSessionIfDue", () => {
  beforeEach(() => {
    mocks.validateUsersSession.mockReset()
    mocks.logError.mockClear()
  })

  it("skips validation without a string session id", async () => {
    await expect(validateUsersSessionIfDue({})).resolves.toBe(false)
    await expect(validateUsersSessionIfDue({ sessionId: 42 })).resolves.toBe(false)
    expect(mocks.validateUsersSession).not.toHaveBeenCalled()
  })

  it("skips validation inside the check interval and treats non-number checks as due", async () => {
    const now = Math.floor(Date.now() / 1000)
    await expect(validateUsersSessionIfDue({ sessionId: "s", usersCheckedAt: now })).resolves.toBe(false)
    expect(mocks.validateUsersSession).not.toHaveBeenCalled()

    mocks.validateUsersSession.mockResolvedValue(undefined)
    const token = { sessionId: "s", usersCheckedAt: "never" }
    await expect(validateUsersSessionIfDue(token)).resolves.toBe(false)
    expect(token.usersCheckedAt).toBeGreaterThan(0)
  })

  it("stamps usersCheckedAt and returns false when the session is valid", async () => {
    mocks.validateUsersSession.mockResolvedValue(undefined)
    const token = { sessionId: "s", usersCheckedAt: 0 }
    await expect(validateUsersSessionIfDue(token)).resolves.toBe(false)
    expect(mocks.validateUsersSession).toHaveBeenCalledWith("s")
    expect(Math.abs((token.usersCheckedAt as number) - Math.floor(Date.now() / 1000))).toBeLessThan(5)
  })

  it("returns true only for unauthenticated users errors", async () => {
    mocks.validateUsersSession.mockRejectedValueOnce(new UsersServiceError("unauthenticated", "gone"))
    await expect(validateUsersSessionIfDue({ sessionId: "s", usersCheckedAt: 0 })).resolves.toBe(true)

    mocks.validateUsersSession.mockRejectedValueOnce(new UsersServiceError("internal", "boom"))
    await expect(validateUsersSessionIfDue({ sessionId: "s", usersCheckedAt: 0 })).resolves.toBe(false)
    expect(mocks.logError).toHaveBeenCalled()

    mocks.validateUsersSession.mockRejectedValueOnce(new Error("network"))
    await expect(validateUsersSessionIfDue({ sessionId: "s", usersCheckedAt: 0 })).resolves.toBe(false)
  })
})

describe("jwt callback", () => {
  beforeEach(() => {
    mocks.authenticateOAuth.mockReset()
    mocks.validateUsersSession.mockReset()
    mocks.validateUsersSession.mockResolvedValue(undefined)
  })

  it("applies session updates on the update trigger", async () => {
    const jwt = createJwtCallback(undefined)
    const token = { sessionId: "s", usersCheckedAt: Math.floor(Date.now() / 1000) }
    const result = await jwt({
      token,
      trigger: "update",
      session: { name: "New Name" },
    } as never)
    expect(result).toMatchObject({ name: "New Name" })

    const blank = await jwt({ token: { ...token }, trigger: "update", session: { name: "  " } } as never)
    expect(blank).not.toMatchObject({ name: "  " })
    const nonString = await jwt({ token: { ...token }, trigger: "update", session: { name: 42 } } as never)
    expect(nonString).not.toMatchObject({ name: 42 })
    const noSession = await jwt({ token: { ...token }, trigger: "update" } as never)
    expect(noSession).toMatchObject({ sessionId: "s" })
  })

  it("exchanges google/github accounts for a users session, preferring params.request for client info", async () => {
    mocks.authenticateOAuth.mockResolvedValue(oauthUser)
    const closureRequest = fakeRequest()
    const jwt = createJwtCallback(closureRequest)
    const paramsRequest = { headers: new Headers({ "x-client-ip": "9.9.9.9", "user-agent": "UA" }) }
    const result = await jwt({
      token: {},
      account: { provider: "google", id_token: "tok" },
      request: paramsRequest,
    } as never)
    expect(mocks.authenticateOAuth).toHaveBeenCalledWith(expect.objectContaining({ provider: "google" }), {
      ipAddress: "9.9.9.9",
      userAgent: "UA",
    })
    expect(result).toMatchObject({
      sessionId: "sess-oauth",
      sub: "u1",
      name: "Ada Lovelace",
      email: "ada@example.com",
      picture: "img.png",
    })
  })

  it("falls back to the closure request without params.request", async () => {
    mocks.authenticateOAuth.mockResolvedValue(oauthUser)
    const closureRequest = { headers: new Headers({ "user-agent": "ClosureUA" }) } as never
    const jwt = createJwtCallback(closureRequest)
    await jwt({ token: {}, account: { provider: "github", access_token: "t" } } as never)
    expect(mocks.authenticateOAuth).toHaveBeenCalledWith(expect.anything(), { userAgent: "ClosureUA" })
  })

  it("stamps credential users and short-circuits the due check", async () => {
    const jwt = createJwtCallback(undefined)
    const before = Math.floor(Date.now() / 1000)
    const result = await jwt({ token: {}, user: { id: "u", sessionId: "sess-cred" } } as never)
    expect(result).toMatchObject({ sessionId: "sess-cred" })
    expect((result as { usersCheckedAt: number }).usersCheckedAt).toBeGreaterThanOrEqual(before)
    expect(mocks.validateUsersSession).not.toHaveBeenCalled()
  })

  it("returns null when the due check finds an expired users session", async () => {
    mocks.validateUsersSession.mockRejectedValueOnce(new UsersServiceError("unauthenticated", "gone"))
    const jwt = createJwtCallback(undefined)
    const result = await jwt({
      token: { sessionId: "s", usersCheckedAt: 0 },
      account: { provider: "apple" },
    } as never)
    expect(result).toBeNull()
  })

  it("returns the token unchanged when validation passes or is not due", async () => {
    const jwt = createJwtCallback(undefined)
    const token = { sessionId: "s", usersCheckedAt: Math.floor(Date.now() / 1000) }
    const result = await jwt({ token } as never)
    expect(result).toBe(token)
  })
})

describe("signIn callback", () => {
  beforeEach(() => {
    mocks.getToken.mockReset()
    mocks.linkOAuthAccount.mockReset()
  })

  const linkCookie = (provider: "google" | "github") =>
    `detectai-oauth-link=${encodeLinkIntent(provider, Math.floor(Date.now() / 1000))}`

  it("allows non-OAuth and other-provider sign-ins immediately", async () => {
    const signIn = createSignInCallback(fakeRequest(linkCookie("google")))
    await expect(signIn({ account: undefined } as never)).resolves.toBe(true)
    await expect(signIn({ account: { provider: "credentials" } } as never)).resolves.toBe(true)
  })

  it("allows OAuth sign-ins without a matching link intent", async () => {
    const noCookie = createSignInCallback(fakeRequest())
    await expect(noCookie({ account: { provider: "google" } } as never)).resolves.toBe(true)

    const mismatched = createSignInCallback(fakeRequest(linkCookie("github")))
    await expect(mismatched({ account: { provider: "google" } } as never)).resolves.toBe(true)
    expect(mocks.getToken).not.toHaveBeenCalled()
  })

  it("allows a matching intent when no request/session is available", async () => {
    const noRequest = createSignInCallback(undefined)
    await expect(noRequest({ account: { provider: "google" } } as never)).resolves.toBe(true)

    const signIn = createSignInCallback(fakeRequest(linkCookie("google")))
    mocks.getToken.mockResolvedValue(null)
    await expect(signIn({ account: { provider: "google" } } as never)).resolves.toBe(true)

    mocks.getToken.mockResolvedValue({ sessionId: 123 })
    await expect(signIn({ account: { provider: "google" } } as never)).resolves.toBe(true)
    expect(mocks.linkOAuthAccount).not.toHaveBeenCalled()
  })

  it("redirects to the linked settings URL on success", async () => {
    mocks.getToken.mockResolvedValue({ sessionId: "sess-9" })
    mocks.linkOAuthAccount.mockResolvedValue({ ok: true, accounts: [] })
    const signIn = createSignInCallback(fakeRequest(linkCookie("google")))
    const account = { provider: "google", id_token: "tok" }
    await expect(signIn({ account } as never)).resolves.toBe("/settings?link=linked&provider=google")
    expect(mocks.getToken).toHaveBeenCalledWith({ req: expect.anything(), secret: "test-auth-secret" })
    expect(mocks.linkOAuthAccount).toHaveBeenCalledWith(account, "sess-9")
  })

  it("redirects with link_error and the error key on failure", async () => {
    mocks.getToken.mockResolvedValue({ sessionId: "sess-9" })
    mocks.linkOAuthAccount.mockResolvedValue({ ok: false, key: "provider_linked" })
    const signIn = createSignInCallback(fakeRequest(linkCookie("github")))
    await expect(signIn({ account: { provider: "github" } } as never)).resolves.toBe(
      "/settings?link_error=provider_linked&provider=github",
    )
  })
})

describe("authLogger", () => {
  it("forwards error/warn/debug to the observability logger", () => {
    authLogger.error(new Error("boom"))
    authLogger.warn("some_code")
    authLogger.debug("detail", { x: 1 })
    expect(mocks.logError).toHaveBeenCalledWith({ err: expect.any(Error) }, "auth.js error")
    expect(mocks.logWarn).toHaveBeenCalledWith({ authCode: "some_code" }, "auth.js warning")
    expect(mocks.logDebug).toHaveBeenCalledWith({ authCode: "detail", metadata: { x: 1 } }, "auth.js debug")
  })
})

describe("providers", () => {
  it("wires github/google with env credentials and credentials authorize via authenticate", async () => {
    expect(providers.map((p) => (p as { id?: string }).id)).toEqual(["github", "google", "credentials"])
    expect(mocks.githubConfig).toEqual({ clientId: "gh-id", clientSecret: "gh-secret" })
    expect(mocks.googleConfig).toEqual({ clientId: "g-id", clientSecret: "g-secret" })

    mocks.authenticate.mockResolvedValue({ id: "u1" })
    const authorize = mocks.credentialsConfig?.authorize as (
      credentials: unknown,
      request: unknown,
    ) => Promise<unknown>
    const request = { headers: new Headers({ "user-agent": "UA" }) }
    await expect(authorize({ email: "a@b.c" }, request)).resolves.toEqual({ id: "u1" })
    expect(mocks.authenticate).toHaveBeenCalledWith({ email: "a@b.c" }, { userAgent: "UA" })
  })
})
