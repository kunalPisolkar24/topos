import { KNOWN_DEV_AUTH_SECRETS } from "../constants"
import type { ServerConfig } from "../types"

export function assertDeploymentGuards(
  config: ServerConfig,
  vercelEnv: string | undefined,
): void {
  const problems: string[] = []

  if (vercelEnv === "production" && config.envType !== "prod") {
    problems.push("NEXT_PUBLIC_ENV_TYPE must be prod when VERCEL_ENV is production")
  }

  if (config.envType === "prod") {
    if (config.authSecret.length < 32 || KNOWN_DEV_AUTH_SECRETS.has(config.authSecret)) {
      problems.push("AUTH_SECRET must be a real secret in prod")
    }
  }

  if (problems.length > 0) {
    throw new Error(`Invalid web configuration:\n- ${problems.join("\n- ")}`)
  }
}
