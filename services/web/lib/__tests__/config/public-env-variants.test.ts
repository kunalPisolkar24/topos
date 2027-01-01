// @vitest-environment node
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"

beforeEach(() => {
  vi.resetModules()
})

afterEach(() => {
  vi.unstubAllEnvs()
  vi.resetModules()
})

describe("publicEnv variants (fresh module per env)", () => {
  it("production env type is reflected", async () => {
    vi.stubEnv("NEXT_PUBLIC_ENV_TYPE", "prod")
    const { publicEnv } = await import("@/lib/config/public-env")
    expect(publicEnv.envType).toBe("prod")
  })

  it("placeholder turnstile site keys count as unconfigured", async () => {
    vi.stubEnv("NEXT_PUBLIC_TURNSTILE_SITE_KEY", "dummy")
    const { publicEnv } = await import("@/lib/config/public-env")
    expect(publicEnv.turnstile.isConfigured).toBe(false)
    expect(publicEnv.turnstile.siteKey).toBe("dummy")
  })
})
