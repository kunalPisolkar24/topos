import { CredentialsSignin } from "next-auth"

import type { LinkOAuthErrorKey } from "@/features/auth/services/types"
import { getLogger } from "@/lib/observability/logger"
import { getTelemetry } from "@/lib/observability/observability"
import type { AuthFailureReason } from "@/lib/observability/types"
import { UsersServiceError } from "@/lib/users/errors"

const log = getLogger({ module: "auth" })

export function fail(code: string): never {
  getTelemetry().recordAuthFailure(code as AuthFailureReason)
  const error = new CredentialsSignin()
  error.message = `authentication failed: ${code}`
  // Expected failures are already shown in the UI; Auth.js otherwise dumps the stack.
  delete error.stack
  throw Object.assign(error, { code })
}

export function serviceFailure(error: unknown, registration: boolean): never {
  if (error instanceof UsersServiceError) {
    if (registration && error.code === "already_exists") fail("email_taken")
    if (!registration && (error.code === "unauthenticated" || error.code === "invalid_argument")) {
      fail("invalid_credentials")
    }
  }
  log.error(
    { err: error, code: error instanceof UsersServiceError ? error.code : undefined },
    "users service authentication failed",
  )
  fail("service_unavailable")
}

export function oauthServiceFailure(error: unknown): never {
  if (error instanceof UsersServiceError) {
    switch (error.oauthError ?? error.code) {
      case "verification_failed":
      case "unauthenticated":
        fail("verification_failed")
      case "email_mismatch":
        fail("email_mismatch")
      case "email_unverified":
      case "failed_precondition":
        fail("email_unverified")
      case "provider_linked":
      case "already_exists":
        fail("provider_linked")
    }
  }
  log.error(
    {
      err: error,
      code: error instanceof UsersServiceError ? error.code : undefined,
      oauthError: error instanceof UsersServiceError ? error.oauthError : undefined,
    },
    "oauth authentication failed",
  )
  fail("service_unavailable")
}

export function linkErrorKey(error: unknown): LinkOAuthErrorKey {
  if (error instanceof UsersServiceError) {
    let key: LinkOAuthErrorKey | undefined
    switch (error.oauthError ?? error.code) {
      case "verification_failed":
        key = "verification_failed"
        break
      case "unauthenticated":
        key = "session_expired"
        break
      case "email_mismatch":
        key = "email_mismatch"
        break
      case "email_unverified":
      case "failed_precondition":
        key = "email_unverified"
        break
      case "provider_linked":
      case "already_exists":
        key = "provider_linked"
        break
      case "invalid_argument":
        key = "invalid_argument"
        break
    }
    if (key) {
      getTelemetry().recordAuthFailure(key as AuthFailureReason)
      return key
    }
  }
  log.error({ err: error }, "oauth account linking failed")
  getTelemetry().recordAuthFailure("service_unavailable")
  return "service_unavailable"
}
