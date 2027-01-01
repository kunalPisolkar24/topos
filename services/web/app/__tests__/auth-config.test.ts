// @vitest-environment node
import { beforeEach, describe, expect, it, vi } from "vitest"

const h = vi.hoisted(() => ({
  configFactory: null as ((request: unknown) => Record<string, unknown>) | null,
  jwtFactoryCalls: [] as unknown[][],
  signInFactoryCalls: [] as unknown[][],
  nextAuthReturn: {
    handlers: { GET: "handler-get", POST: "handler-post" },
    auth: vi.fn(),
    signIn: vi.fn(),
    signOut: vi.fn(),
  },
  credentialProviderConfig: null as Record<string, unknown> | null,
}))

vi.mock("next-auth", () => ({
  default: (factory: (request: unknown) => Record<string, unknown>) => {
    h.configFactory = factory
    return h.nextAuthReturn
  },
}))

vi.mock("next-auth/jwt", () => ({ getToken: vi.fn(async () => null) }))

vi.mock("next-auth/providers/credentials", () => ({
  default: (config: Record<string, unknown>) => {
    h.credentialProviderConfig = config
    return { id: "credentials", ...config }
  },
}))
vi.mock("next-auth/providers/github", () => ({
  default: (config: Record<string, unknown>) => ({ id: "github", ...config }),
}))
vi.mock("next-auth/providers/google", () => ({
  default: (config: Record<string, unknown>) => ({ id: "google", ...config }),
}))

vi.mock("@/lib/config/env", () => ({
  env: {
    auth: {
      secret: "test-secret-value",
      github: { id: "gh-id", secret: "gh-secret" },
      google: { id: "g-id", secret: "g-secret" },
    },
    users: { url: "http://users.test", apiKey: "users-key" },
    documentParser: { url: "http://parser.test", apiKey: "parser-key" },
  },
  isDev: true,
}))

vi.mock("@/lib/observability/logger", () => ({
  getLogger: () => ({ error: vi.fn(), warn: vi.fn(), debug: vi.fn() }),
}))

vi.mock("@/lib/auth/callbacks/jwt", async (importOriginal) => {
  const original = (await importOriginal()) as {
    createJwtCallback: (request: unknown) => unknown
  }
  return {
    createJwtCallback: (...args: unknown[]) => {
      h.jwtFactoryCalls.push(args)
      return original.createJwtCallback(args[0])
    },
  }
})

vi.mock("@/lib/auth/callbacks/sign-in", async (importOriginal) => {
  const original = (await importOriginal()) as {
    createSignInCallback: (request: unknown) => unknown
  }
  return {
    createSignInCallback: (...args: unknown[]) => {
      h.signInFactoryCalls.push(args)
      return original.createSignInCallback(args[0])
    },
  }
})

import { auth, handlers, signIn, signOut } from "@/auth"
import { sessionCallback } from "@/lib/auth/callbacks/session"
import { authLogger } from "@/lib/auth/logger"
import { providers } from "@/lib/auth/providers"

function fakeRequest() {
  return {
    headers: {
      get: () => null,
    },
    nextUrl: { pathname: "/api/auth/callback/google" },
  }
}

beforeEach(() => {
  h.jwtFactoryCalls = []
  h.signInFactoryCalls = []
})

describe("auth.ts wiring", () => {
  it("exports the mocked NextAuth pieces verbatim", () => {
    expect(handlers).toBe(h.nextAuthReturn.handlers)
    expect(auth).toBe(h.nextAuthReturn.auth)
    expect(signIn).toBe(h.nextAuthReturn.signIn)
    expect(signOut).toBe(h.nextAuthReturn.signOut)
    expect(h.configFactory).not.toBeNull()
  })

  it("config factory captures providers, jwt session strategy, secret/trustHost, pages, logger", () => {
    const config = h.configFactory!(fakeRequest())
    expect(config.providers).toBe(providers)
    expect(Array.isArray(config.providers)).toBe(true)
    expect(config.session).toEqual({ strategy: "jwt" })
    expect(config.secret).toBe("test-secret-value")
    expect(config.trustHost).toBe(true)
    expect(config.pages).toEqual({ signIn: "/login", error: "/login" })
    expect(config.logger).toBe(authLogger)
  })

  it("callbacks are built through the real factories with the current request", async () => {
    const request = fakeRequest()
    const config = h.configFactory!(request)
    expect(h.jwtFactoryCalls).toEqual([[request]])
    expect(h.signInFactoryCalls).toEqual([[request]])

    const callbacks = config.callbacks as {
      jwt: (params: Record<string, unknown>) => Promise<Record<string, unknown>>
      signIn: (params: Record<string, unknown>) => Promise<unknown>
      session: typeof sessionCallback
    }
    expect(callbacks.session).toBe(sessionCallback)

    // real jwt factory: update trigger syncs the session name onto the token
    const token: Record<string, unknown> = {}
    const updated = await callbacks.jwt({
      token,
      trigger: "update",
      session: { name: "Renamed User" },
    })
    expect(updated).toBe(token)
    expect(token.name).toBe("Renamed User")

    // real sign-in factory: non-OAuth accounts pass straight through
    await expect(
      callbacks.signIn({ account: { provider: "credentials" } }),
    ).resolves.toBe(true)
    // OAuth account without a link-intent cookie also passes through
    await expect(callbacks.signIn({ account: { provider: "google" } })).resolves.toBe(true)
  })

  it("provider definitions come from the real providers module (credentials authorize wired)", () => {
    const ids = (providers as Array<{ id?: string }>).map((p) => p.id)
    expect(ids).toContain("credentials")
    expect(h.credentialProviderConfig).not.toBeNull()
    expect(typeof h.credentialProviderConfig?.authorize).toBe("function")
  })
})
