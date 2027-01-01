import { validateUsersSession } from "@/features/auth/services/session"
import { SESSION_CHECK_INTERVAL_SECONDS } from "@/lib/auth/constants"
import type { SessionToken } from "@/lib/auth/types"
import { getLogger } from "@/lib/observability/logger"
import { UsersServiceError } from "@/lib/users/errors"

const log = getLogger({ module: "session" })

// Validates the users-service session at most hourly; GetMe also slides
// its expiry forward server-side. Returns true when the users service
// says the session is expired or revoked, so the caller can invalidate
// the local token. Transient failures keep the session and retry on the
// next window.
export async function validateUsersSessionIfDue(token: SessionToken): Promise<boolean> {
  if (typeof token.sessionId !== "string") return false

  const now = Math.floor(Date.now() / 1000)
  const lastCheckedAt = typeof token.usersCheckedAt === "number" ? token.usersCheckedAt : 0
  if (now - lastCheckedAt < SESSION_CHECK_INTERVAL_SECONDS) return false

  token.usersCheckedAt = now
  try {
    await validateUsersSession(token.sessionId)
    return false
  } catch (error) {
    if (error instanceof UsersServiceError && error.code === "unauthenticated") {
      return true
    }
    log.error({ err: error, outcome: "degraded" }, "users service session validation failed")
    return false
  }
}
