import { z } from "zod"

import { devDefaults } from "./constants"
import type { PublicConfig, RawPublicEnv, RawServerEnv, ServerConfig } from "./types"
import { assertDeploymentGuards } from "./utils/assert-deployment-guards"

export const envTypeSchema = z.enum(["dev", "prod"]).default("dev")

export const publicSchema = z.object({
  envType: envTypeSchema,
  siteKey: z.string().min(1),
  paddleClientToken: z.string().default(""),
  paddleMonthlyPriceId: z.string().default(""),
  paddleYearlyPriceId: z.string().default(""),
})

export const logLevelSchema = z
  .enum(["trace", "debug", "info", "warn", "error", "fatal"])
  .default("info")

export const NEW_RELIC_LICENSE_KEY_MIN_LENGTH = 16

const serverObjectSchema = z.object({
  envType: envTypeSchema,
  authSecret: z.string().min(32),
  authUrl: z.url().optional(),
  githubId: z.string().min(1),
  githubSecret: z.string().min(1),
  googleId: z.string().min(1),
  googleSecret: z.string().min(1),
  turnstileSecretKey: z.string().min(1),
  usersServiceUrl: z.url(),
  usersServiceApiKey: z.string().min(1),
  documentParserUrl: z.url(),
  documentParserApiKey: z.string().min(1),
  otelEndpoint: z.url().optional(),
  newRelicLicenseKey: z.string().optional(),
  otelServiceName: z.string().min(1).default("web"),
  otelTraceSampleRatio: z.coerce.number().min(0).max(1).default(1),
  logLevel: logLevelSchema,
})

export const serverSchema = serverObjectSchema.superRefine((config, ctx) => {
  if (
    config.otelEndpoint &&
    (config.newRelicLicenseKey === undefined ||
      config.newRelicLicenseKey.length < NEW_RELIC_LICENSE_KEY_MIN_LENGTH)
  ) {
    ctx.addIssue({
      code: "custom",
      path: ["newRelicLicenseKey"],
      message: `OTEL_EXPORTER_OTLP_ENDPOINT is set, so NEW_RELIC_LICENSE_KEY must be at least ${NEW_RELIC_LICENSE_KEY_MIN_LENGTH} characters (the ingest license key)`,
    })
  }
})

export function parsePublicEnv(raw: RawPublicEnv): PublicConfig {
  const envType = envTypeSchema.parse(raw.envType)

  return publicSchema.parse({
    envType,
    siteKey: raw.siteKey,
    paddleClientToken: raw.paddleClientToken ?? "",
    paddleMonthlyPriceId: raw.paddleMonthlyPriceId ?? "",
    paddleYearlyPriceId: raw.paddleYearlyPriceId ?? "",
  })
}

export function parseServerEnv(raw: RawServerEnv, vercelEnv?: string): ServerConfig {
  const envType = envTypeSchema.parse(raw.envType)
  const defaults = envType === "dev" ? devDefaults : undefined

  const config = serverSchema.parse({
    envType,
    authSecret: raw.authSecret ?? defaults?.authSecret,
    authUrl: raw.authUrl ?? defaults?.authUrl,
    githubId: raw.githubId ?? defaults?.githubId,
    githubSecret: raw.githubSecret ?? defaults?.githubSecret,
    googleId: raw.googleId ?? defaults?.googleId,
    googleSecret: raw.googleSecret ?? defaults?.googleSecret,
    turnstileSecretKey: raw.turnstileSecretKey,
    usersServiceUrl: raw.usersServiceUrl ?? defaults?.usersServiceUrl,
    usersServiceApiKey: raw.usersServiceApiKey ?? defaults?.usersServiceApiKey,
    documentParserUrl: raw.documentParserUrl ?? defaults?.documentParserUrl,
    documentParserApiKey: raw.documentParserApiKey ?? defaults?.documentParserApiKey,
    otelEndpoint: raw.otelEndpoint,
    newRelicLicenseKey: raw.newRelicLicenseKey,
    otelServiceName: raw.otelServiceName,
    otelTraceSampleRatio: raw.otelTraceSampleRatio,
    logLevel: raw.logLevel,
  })

  assertDeploymentGuards(config, vercelEnv)
  return config
}
