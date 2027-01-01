import { AUTH_COPY } from "@/features/auth/constants"

const TURNSTILE_ERROR_MESSAGES: Record<string, string> = {
  expired: AUTH_COPY.turnstile.expired,
  timeout: AUTH_COPY.turnstile.timeout,
  unsupported: AUTH_COPY.turnstile.unsupported,
  config: AUTH_COPY.turnstile.config,
}

export function turnstileErrorMessage(
  errorCode: string | null,
  isConfigured: boolean,
): string | null {
  if (!isConfigured) return AUTH_COPY.turnstile.config
  if (!errorCode) return null
  return TURNSTILE_ERROR_MESSAGES[errorCode] ?? AUTH_COPY.turnstile.fallback
}
