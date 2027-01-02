import type { ServerInput } from "./types"

export const DEV_AUTH_SECRET = "dev-auth-secret-not-for-production-32chars"

export const PLACEHOLDER_TURNSTILE_SITE_KEYS = new Set([
  "mock-turnstile-site-key-not-configured",
  "dummy",
])

export const KNOWN_DEV_AUTH_SECRETS = new Set([DEV_AUTH_SECRET])

export const devDefaults: ServerInput = {
  authSecret: DEV_AUTH_SECRET,
  authUrl: "http://localhost:3000",
  githubId: "dev-github-client-id",
  githubSecret: "dev-github-client-secret",
  googleId: "dev-google-client-id",
  googleSecret: "dev-google-client-secret",
  usersServiceUrl: "http://localhost:8090",
  usersServiceApiKey: "local-dev-api-key-16-chars",
  gatewayUrl: "http://localhost:4000/graphql",
  documentParserUrl: "http://localhost:8000",
  documentParserApiKey: "change-me-min-16-chars",
}
