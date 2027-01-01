// @vitest-environment node
import { describe, expect, it } from "vitest"

import { DEV_AUTH_SECRET } from "@/lib/config/constants"
import { env, isDev, isProd } from "@/lib/config/env"
import { publicEnv } from "@/lib/config/public-env"
import { parsePublicEnv, parseServerEnv } from "@/lib/config/schema"
import { assertDeploymentGuards } from "@/lib/config/utils/assert-deployment-guards"
import type { RawServerEnv, ServerConfig } from "@/lib/config/types"

function rawEnv(overrides: Partial<RawServerEnv> = {}): RawServerEnv {
  return {
    envType: "prod",
    authSecret: "prod-auth-secret-prod-auth-secret-32",
    authUrl: "https://detectai.example.com",
    githubId: "gh-id",
    githubSecret: "gh-secret",
    googleId: "g-id",
    googleSecret: "g-secret",
    turnstileSecretKey: "turnstile-secret",
    usersServiceUrl: "http://localhost:8090",
    usersServiceApiKey: "users-api-key",
    documentParserUrl: "http://localhost:8000",
    documentParserApiKey: "parser-api-key",
    otelEndpoint: undefined,
    newRelicLicenseKey: undefined,
    otelServiceName: undefined,
    otelTraceSampleRatio: undefined,
    logLevel: undefined,
    ...overrides,
  }
}

describe("parseServerEnv", () => {
  it("applies defaults in dev for optional server values", () => {
    const config = parseServerEnv(
      rawEnv({
        envType: "dev",
        authSecret: undefined,
        authUrl: undefined,
        githubId: undefined,
        githubSecret: undefined,
        googleId: undefined,
        googleSecret: undefined,
        usersServiceUrl: undefined,
        usersServiceApiKey: undefined,
        documentParserUrl: undefined,
        documentParserApiKey: undefined,
      }),
    )
    expect(config.envType).toBe("dev")
    expect(config.authSecret.length).toBeGreaterThanOrEqual(32)
    expect(config.usersServiceUrl).toBe("http://localhost:8090")
    expect(config.otelServiceName).toBe("web")
    expect(config.otelTraceSampleRatio).toBe(1)
    expect(config.logLevel).toBe("info")
  })

  it("defaults envType to dev when unset", () => {
    expect(parseServerEnv(rawEnv({ envType: undefined })).envType).toBe("dev")
  })

  it("rejects an unknown env type and missing prod requirements", () => {
    expect(() => parseServerEnv(rawEnv({ envType: "staging" }))).toThrow()
    expect(() => parseServerEnv(rawEnv({ authSecret: "short" }))).toThrow()
    expect(() => parseServerEnv(rawEnv({ turnstileSecretKey: undefined }))).toThrow()
    expect(() => parseServerEnv(rawEnv({ usersServiceUrl: "not-a-url" }))).toThrow()
  })

  it("honors explicit otel ratio and log level", () => {
    const config = parseServerEnv(rawEnv({ otelTraceSampleRatio: "0.25", logLevel: "debug" }))
    expect(config.otelTraceSampleRatio).toBe(0.25)
    expect(config.logLevel).toBe("debug")
    expect(() => parseServerEnv(rawEnv({ otelTraceSampleRatio: "2" }))).toThrow()
    expect(() => parseServerEnv(rawEnv({ logLevel: "verbose" }))).toThrow()
  })

  it("requires a sufficiently long license key when an otel endpoint is set", () => {
    const endpoint = "https://otel.example.com"
    expect(() => parseServerEnv(rawEnv({ otelEndpoint: endpoint }))).toThrow(/NEW_RELIC_LICENSE_KEY/)
    expect(() =>
      parseServerEnv(rawEnv({ otelEndpoint: endpoint, newRelicLicenseKey: "short" })),
    ).toThrow(/NEW_RELIC_LICENSE_KEY/)
    const config = parseServerEnv(
      rawEnv({ otelEndpoint: endpoint, newRelicLicenseKey: "1234567890abcdef" }),
    )
    expect(config.newRelicLicenseKey).toBe("1234567890abcdef")
  })
})

describe("assertDeploymentGuards", () => {
  const prodConfig = (): ServerConfig => parseServerEnv(rawEnv()) as ServerConfig

  it("passes valid production config on Vercel production", () => {
    expect(() => assertDeploymentGuards(prodConfig(), "production")).not.toThrow()
    expect(() => assertDeploymentGuards(prodConfig(), undefined)).not.toThrow()
  })

  it("rejects non-prod envType on Vercel production", () => {
    const devConfig = parseServerEnv(rawEnv({ envType: "dev" }))
    expect(() => assertDeploymentGuards(devConfig, "production")).toThrow(/NEXT_PUBLIC_ENV_TYPE must be prod/)
    expect(() => assertDeploymentGuards(devConfig, "preview")).not.toThrow()
  })

  it("rejects known dev secrets and short secrets in prod", () => {
    const devSecret = DEV_AUTH_SECRET
    expect(() =>
      assertDeploymentGuards({ ...prodConfig(), authSecret: devSecret }, undefined),
    ).toThrow(/AUTH_SECRET must be a real secret/)
    expect(() =>
      assertDeploymentGuards({ ...prodConfig(), authSecret: "short" }, undefined),
    ).toThrow(/Invalid web configuration/)
  })

  it("collects multiple problems into one error", () => {
    const devConfig = parseServerEnv(rawEnv({ envType: "dev" }))
    expect(() => assertDeploymentGuards({ ...devConfig, envType: "prod", authSecret: "x" }, "production")).toThrow(
      /AUTH_SECRET/,
    )
    let message = ""
    try {
      assertDeploymentGuards({ ...devConfig, authSecret: "short" }, "production")
    } catch (error) {
      message = (error as Error).message
    }
    expect(message).toContain("NEXT_PUBLIC_ENV_TYPE")
  })

  it("parseServerEnv enforces the Vercel production guard", () => {
    expect(() => parseServerEnv(rawEnv({ envType: "dev" }), "production")).toThrow(/NEXT_PUBLIC_ENV_TYPE/)
    expect(parseServerEnv(rawEnv(), "production").envType).toBe("prod")
  })
})

describe("parsePublicEnv", () => {
  it("defaults paddle fields and requires a site key", () => {
    const config = parsePublicEnv({
      envType: undefined,
      siteKey: "site-key",
      paddleClientToken: undefined,
      paddleMonthlyPriceId: undefined,
      paddleYearlyPriceId: undefined,
    })
    expect(config).toEqual({
      envType: "dev",
      siteKey: "site-key",
      paddleClientToken: "",
      paddleMonthlyPriceId: "",
      paddleYearlyPriceId: "",
    })
    const raw = (overrides: Record<string, unknown>) =>
      ({
        envType: undefined,
        siteKey: "k",
        paddleClientToken: undefined,
        paddleMonthlyPriceId: undefined,
        paddleYearlyPriceId: undefined,
        ...overrides,
      }) as never
    expect(() => parsePublicEnv(raw({ siteKey: undefined }))).toThrow()
    expect(() => parsePublicEnv(raw({ envType: "staging" }))).toThrow()
  })

  it("keeps explicit values", () => {
    const config = parsePublicEnv({
      envType: "prod",
      siteKey: "k",
      paddleClientToken: "tok",
      paddleMonthlyPriceId: "m",
      paddleYearlyPriceId: "y",
    })
    expect(config.envType).toBe("prod")
    expect(config.paddleClientToken).toBe("tok")
  })
})

describe("env modules under the test environment", () => {
  it("isDev and exposes the parsed server shape", () => {
    expect(isDev).toBe(true)
    expect(isProd).toBe(false)
    expect(env.envType).toBe("dev")
    expect(env.auth.secret.length).toBeGreaterThanOrEqual(32)
    expect(env.turnstile.secretKey).toBe("test-turnstile-secret-key")
    expect(env.observability.serviceName).toBe("web")
    expect(env.observability.serviceVersion).toBe("0.1.0")
    expect(env.observability.endpoint).toBeUndefined()
  })

  it("publicEnv reflects unconfigured paddle and a real turnstile key", () => {
    expect(publicEnv.envType).toBe("dev")
    expect(publicEnv.turnstile.isConfigured).toBe(true)
    expect(publicEnv.turnstile.siteKey).toBe("test-turnstile-site-key")
    expect(publicEnv.paddle.isConfigured).toBe(false)
    expect(publicEnv.paddle.environment).toBe("sandbox")
  })
})
