import packageJson from "../../package.json"
import { parseServerEnv } from "./schema"
import type { RawServerEnv } from "./types"

const raw: RawServerEnv = {
  envType: process.env.NEXT_PUBLIC_ENV_TYPE,
  authSecret: process.env.AUTH_SECRET,
  authUrl: process.env.AUTH_URL,
  githubId: process.env.AUTH_GITHUB_ID,
  githubSecret: process.env.AUTH_GITHUB_SECRET,
  googleId: process.env.AUTH_GOOGLE_ID,
  googleSecret: process.env.AUTH_GOOGLE_SECRET,
  turnstileSecretKey: process.env.TURNSTILE_SECRET_KEY,
  usersServiceUrl: process.env.USERS_SERVICE_URL,
  usersServiceApiKey: process.env.USERS_SERVICE_API_KEY,
  gatewayUrl: process.env.GATEWAY_URL,
  documentParserUrl: process.env.DOCUMENT_PARSER_URL,
  documentParserApiKey: process.env.DOCUMENT_PARSER_API_KEY,
  otelEndpoint: process.env.OTEL_EXPORTER_OTLP_ENDPOINT || undefined,
  newRelicLicenseKey: process.env.NEW_RELIC_LICENSE_KEY || undefined,
  otelServiceName: process.env.OTEL_SERVICE_NAME,
  otelTraceSampleRatio: process.env.OTEL_TRACE_SAMPLE_RATIO,
  logLevel: process.env.LOG_LEVEL,
}

const parsed = parseServerEnv(raw, process.env.VERCEL_ENV)

export const env = {
  envType: parsed.envType,
  auth: {
    secret: parsed.authSecret,
    url: parsed.authUrl,
    github: { id: parsed.githubId, secret: parsed.githubSecret },
    google: { id: parsed.googleId, secret: parsed.googleSecret },
  },
  turnstile: {
    secretKey: parsed.turnstileSecretKey,
  },
  users: {
    url: parsed.usersServiceUrl,
    apiKey: parsed.usersServiceApiKey,
  },
  gateway: {
    url: parsed.gatewayUrl,
  },
  documentParser: {
    url: parsed.documentParserUrl,
    apiKey: parsed.documentParserApiKey,
  },
  observability: {
    endpoint: parsed.otelEndpoint,
    licenseKey: parsed.newRelicLicenseKey,
    serviceName: parsed.otelServiceName,
    serviceVersion: packageJson.version,
    traceSampleRatio: parsed.otelTraceSampleRatio,
    logLevel: parsed.logLevel,
  },
}

export const isProd = parsed.envType === "prod"
export const isDev = parsed.envType === "dev"
