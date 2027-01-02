const AUTH_ERROR_MESSAGES: Record<string, string> = {
  invalid_credentials: "Invalid email or password.",
  email_taken: "An account with this email or username already exists.",
  captcha_failed: "Verification failed. Retry to continue.",
  service_unavailable: "Authentication is unavailable right now.",
  verification_failed: "We could not verify your social account.",
  email_unverified: "Use a social account with a verified email address.",
  provider_linked: "This social account is already linked to another account.",
  email_mismatch: "Use a social account with the same email as your account.",
  session_expired: "Your session expired. Sign in again and retry.",
  invalid_argument: "That link request was invalid. Try again.",
  unknown: "Something went wrong. Please try again.",
}

export function authErrorMessage(code?: string | null): string {
  return (code && AUTH_ERROR_MESSAGES[code]) || AUTH_ERROR_MESSAGES.unknown
}
