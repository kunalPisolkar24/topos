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
  it("production env type selects the paddle production environment", async () => {
    vi.stubEnv("NEXT_PUBLIC_ENV_TYPE", "prod")
    vi.stubEnv("NEXT_PUBLIC_PADDLE_CLIENT_TOKEN", "live-token")
    vi.stubEnv("NEXT_PUBLIC_PADDLE_MONTHLY_PRICE_ID", "price-m")
    vi.stubEnv("NEXT_PUBLIC_PADDLE_YEARLY_PRICE_ID", "price-y")
    const { publicEnv } = await import("@/lib/config/public-env")
    expect(publicEnv.envType).toBe("prod")
    expect(publicEnv.paddle.environment).toBe("production")
    expect(publicEnv.paddle.isConfigured).toBe(true)
    expect(publicEnv.paddle.priceIds).toEqual({ monthly: "price-m", yearly: "price-y" })
  })

  it("placeholder turnstile site keys count as unconfigured", async () => {
    vi.stubEnv("NEXT_PUBLIC_TURNSTILE_SITE_KEY", "dummy")
    const { publicEnv } = await import("@/lib/config/public-env")
    expect(publicEnv.turnstile.isConfigured).toBe(false)
    expect(publicEnv.turnstile.siteKey).toBe("dummy")
  })

  it("paddle stays unconfigured when any piece is missing", async () => {
    vi.stubEnv("NEXT_PUBLIC_PADDLE_CLIENT_TOKEN", "tok")
    vi.stubEnv("NEXT_PUBLIC_PADDLE_MONTHLY_PRICE_ID", "price-m")
    vi.stubEnv("NEXT_PUBLIC_PADDLE_YEARLY_PRICE_ID", "")
    const { publicEnv } = await import("@/lib/config/public-env")
    expect(publicEnv.paddle.isConfigured).toBe(false)
    expect(publicEnv.paddle.environment).toBe("sandbox")
  })
})
