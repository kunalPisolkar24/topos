import type { z } from "zod"

import { envTypeSchema, logLevelSchema, publicSchema, serverSchema } from "./schema"

export type EnvType = z.infer<typeof envTypeSchema>

export type LogLevel = Exclude<z.infer<typeof logLevelSchema>, undefined>

export type PublicConfig = z.infer<typeof publicSchema>
export type ServerConfig = z.infer<typeof serverSchema>

export type ServerInput = Omit<
  ServerConfig,
  | "envType"
  | "turnstileSecretKey"
  | "otelServiceName"
  | "otelTraceSampleRatio"
  | "logLevel"
> & {
  envType?: EnvType
  turnstileSecretKey?: string
  otelServiceName?: string
  otelTraceSampleRatio?: number
  logLevel?: LogLevel
}

export type RawPublicEnv = {
  envType: string | undefined
  siteKey: string | undefined
  paddleClientToken: string | undefined
  paddleMonthlyPriceId: string | undefined
  paddleYearlyPriceId: string | undefined
}

export type RawServerEnv = {
  envType: string | undefined
  authSecret: string | undefined
  authUrl: string | undefined
  githubId: string | undefined
  githubSecret: string | undefined
  googleId: string | undefined
  googleSecret: string | undefined
  turnstileSecretKey: string | undefined
  usersServiceUrl: string | undefined
  usersServiceApiKey: string | undefined
  documentParserUrl: string | undefined
  documentParserApiKey: string | undefined
  otelEndpoint: string | undefined
  newRelicLicenseKey: string | undefined
  otelServiceName: string | undefined
  otelTraceSampleRatio: string | undefined
  logLevel: string | undefined
}
