"use server"

import type { SiteverifyResponse, VerifyTurnstileResult } from "@/features/auth/actions/interfaces"
import { TurnstileVerifyRequestSchema } from "@/features/auth/schemas/turnstile"
import { env } from "@/lib/config/env"
import {
  AUTH_FAILURE_TURNSTILE_REJECTED,
  AUTH_FAILURE_TURNSTILE_UNAVAILABLE,
} from "@/lib/observability/constants"
import { getLogger } from "@/lib/observability/logger"
import { getTelemetry } from "@/lib/observability/observability"

const log = getLogger({ module: "turnstile" })

const SITEVERIFY_URL = "https://challenges.cloudflare.com/turnstile/v0/siteverify"
const TIMEOUT_MS = 5000

export async function verifyTurnstileAction(
  token: string,
): Promise<VerifyTurnstileResult> {
  const parsed = TurnstileVerifyRequestSchema.safeParse({ token })

  if (!parsed.success) {
    return { verified: false }
  }

  try {
    const { secretKey } = env.turnstile
    const body = new FormData()
    body.append("secret", secretKey)
    body.append("response", parsed.data.token)

    const response = await fetch(SITEVERIFY_URL, {
      method: "POST",
      body,
      signal: AbortSignal.timeout(TIMEOUT_MS),
    })

    if (!response.ok) {
      log.error({ status: response.status }, "Turnstile verification unavailable")
      getTelemetry().recordAuthFailure(AUTH_FAILURE_TURNSTILE_UNAVAILABLE)
      return { verified: false }
    }

    const outcome = (await response.json()) as SiteverifyResponse

    if (!outcome.success) {
      log.warn({ errorCodes: outcome["error-codes"] ?? [] }, "Turnstile rejected token")
      getTelemetry().recordAuthFailure(AUTH_FAILURE_TURNSTILE_REJECTED)
    }

    return { verified: outcome.success }
  } catch (error) {
    log.error({ err: error }, "Turnstile verification failed")
    getTelemetry().recordAuthFailure(AUTH_FAILURE_TURNSTILE_UNAVAILABLE)
    return { verified: false }
  }
}
