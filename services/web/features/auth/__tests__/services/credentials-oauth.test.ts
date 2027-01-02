// @vitest-environment node
import { beforeEach, describe, expect, it, vi } from "vitest"

import { authenticate } from "@/features/auth/services/credentials"
import { authenticateOAuth, linkOAuthAccount } from "@/features/auth/services/oauth"
import { UsersServiceError } from "@/lib/users/errors"

const mocks = vi.hoisted(() => ({
  logError: vi.fn(),
  recordAuthFailure: vi.fn(),
  verifyTurnstileAction: vi.fn(),
  login: vi.fn(),
  register: vi.fn(),
  oauthSignIn: vi.fn(),
  linkOAuthAccountRpc: vi.fn(),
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
  getLogger: () => ({ error: mocks.logError, warn: vi.fn(), info: vi.fn() }),
}))

vi.mock("@/lib/observability/observability", () => ({
  getTelemetry: () => ({ recordAuthFailure: mocks.recordAuthFailure }),
}))

vi.mock("@/features/auth/actions/verify-turnstile", () => ({
  verifyTurnstileAction: mocks.verifyTurnstileAction,
}))

vi.mock("@/lib/users/client", () => ({
  login: mocks.login,
  register: mocks.register,
  oauthSignIn: mocks.oauthSignIn,
  linkOAuthAccount: mocks.linkOAuthAccountRpc,
}))

const session = {
  sessionId: "sess-1",
  user: { id: "u1", email: "Ada@Example.com", name: "Ada Lovelace" },
}

async function failureCode(promise: Promise<unknown>): Promise<string> {
  try {
    await promise
  } catch (error) {
    return (error as { code?: string }).code ?? ""
  }
  throw new Error("expected promise to reject")
}

const validLogin = { email: "Ada@Example.com", password: "password-123", turnstileToken: "tok" }
const validSignup = {
  intent: "signup",
  email: "Ada@Example.com",
  password: "password-123",
  confirmPassword: "password-123",
  username: "ada_lovelace",
  firstName: "Ada",
  lastName: "Lovelace",
  turnstileToken: "tok",
}

describe("authenticate (credentials)", () => {
  beforeEach(() => {
    for (const mock of Object.values(mocks)) mock.mockReset()
    mocks.verifyTurnstileAction.mockResolvedValue({ verified: true })
  })

  it.each([
    { email: "bad", password: "x" },
    { email: "a@b.com", password: "" },
    {},
  ])("rejects invalid login credentials %j", async (credentials) => {
    await expect(failureCode(authenticate(credentials))).resolves.toBe("invalid_credentials")
    expect(mocks.verifyTurnstileAction).not.toHaveBeenCalled()
  })

  it("rejects invalid signup credentials before verification", async () => {
    await expect(
      failureCode(authenticate({ ...validSignup, confirmPassword: "different-123" })),
    ).resolves.toBe("invalid_credentials")
  })

  it("fails with captcha_failed when turnstile rejects (incl. missing token)", async () => {
    mocks.verifyTurnstileAction.mockResolvedValue({ verified: false })
    await expect(failureCode(authenticate(validLogin))).resolves.toBe("captcha_failed")
    expect(mocks.login).not.toHaveBeenCalled()

    await expect(failureCode(authenticate({ email: "a@b.com", password: "x" }))).resolves.toBe("captcha_failed")
    expect(mocks.verifyTurnstileAction).toHaveBeenLastCalledWith("")
  })

  it("logs in with a lowercased trimmed email and passes client info through", async () => {
    mocks.login.mockResolvedValue(session)
    const clientInfo = { ipAddress: "1.2.3.4", userAgent: "UA" }
    await expect(authenticate(validLogin, clientInfo)).resolves.toMatchObject({
      id: "u1",
      sessionId: "sess-1",
      name: "Ada Lovelace",
    })
    expect(mocks.verifyTurnstileAction).toHaveBeenCalledWith("tok")
    expect(mocks.login).toHaveBeenCalledWith(
      { email: "ada@example.com", password: "password-123" },
      clientInfo,
    )
  })

  it("registers on signup intent", async () => {
    mocks.register.mockResolvedValue(session)
    await expect(authenticate(validSignup)).resolves.toMatchObject({ id: "u1" })
    expect(mocks.register).toHaveBeenCalledWith(
      {
        email: "ada@example.com",
        password: "password-123",
        username: "ada_lovelace",
        firstName: "Ada",
        lastName: "Lovelace",
      },
      undefined,
    )
    expect(mocks.login).not.toHaveBeenCalled()
  })

  it("maps login failures to invalid_credentials", async () => {
    mocks.login.mockRejectedValue(new UsersServiceError("unauthenticated", "bad"))
    await expect(failureCode(authenticate(validLogin))).resolves.toBe("invalid_credentials")
  })

  it("maps registration duplicates to email_taken and others to service_unavailable", async () => {
    mocks.register.mockRejectedValue(new UsersServiceError("already_exists", "dup"))
    await expect(failureCode(authenticate(validSignup))).resolves.toBe("email_taken")

    mocks.register.mockRejectedValue(new Error("boom"))
    await expect(failureCode(authenticate(validSignup))).resolves.toBe("service_unavailable")
  })
})

describe("authenticateOAuth", () => {
  beforeEach(() => {
    for (const mock of Object.values(mocks)) mock.mockReset()
  })

  it("rejects accounts without a usable provider token", async () => {
    await expect(failureCode(authenticateOAuth({ provider: "google" }))).resolves.toBe("verification_failed")
    expect(mocks.oauthSignIn).not.toHaveBeenCalled()
  })

  it("signs in via the provider token and returns the authenticated user", async () => {
    mocks.oauthSignIn.mockResolvedValue(session)
    const clientInfo = { ipAddress: "5.5.5.5" }
    await expect(
      authenticateOAuth({ provider: "github", access_token: "gh-tok" }, clientInfo),
    ).resolves.toMatchObject({ id: "u1", email: "Ada@Example.com", name: "Ada Lovelace" })
    expect(mocks.oauthSignIn).toHaveBeenCalledWith({ provider: "github", accessToken: "gh-tok" }, clientInfo)
  })

  it("maps service failures through oauthServiceFailure", async () => {
    mocks.oauthSignIn.mockRejectedValue(new UsersServiceError("internal", "x", "email_mismatch"))
    await expect(
      failureCode(authenticateOAuth({ provider: "google", id_token: "tok" })),
    ).resolves.toBe("email_mismatch")
  })
})

describe("linkOAuthAccount", () => {
  beforeEach(() => {
    for (const mock of Object.values(mocks)) mock.mockReset()
  })

  it("returns verification_failed without calling the service for unusable accounts", async () => {
    await expect(linkOAuthAccount({ provider: "apple" }, "sess")).resolves.toEqual({
      ok: false,
      key: "verification_failed",
    })
    expect(mocks.linkOAuthAccountRpc).not.toHaveBeenCalled()
  })

  it("returns linked accounts on success", async () => {
    const accounts = [{ provider: "google" as const, providerEmail: "a@b.com", connectedAt: null }]
    mocks.linkOAuthAccountRpc.mockResolvedValue(accounts)
    await expect(linkOAuthAccount({ provider: "google", id_token: "tok" }, "sess-9")).resolves.toEqual({
      ok: true,
      accounts,
    })
    expect(mocks.linkOAuthAccountRpc).toHaveBeenCalledWith("sess-9", {
      provider: "google",
      idToken: "tok",
    })
  })

  it("maps service errors to link keys instead of throwing", async () => {
    mocks.linkOAuthAccountRpc.mockRejectedValue(new UsersServiceError("internal", "x", "provider_linked"))
    await expect(linkOAuthAccount({ provider: "github", access_token: "t" }, "sess")).resolves.toEqual({
      ok: false,
      key: "provider_linked",
    })
  })
})
