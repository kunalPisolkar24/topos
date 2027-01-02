import { describe, expect, it } from "vitest"

import { authErrorMessage } from "@/features/auth/errors"
import { turnstileErrorMessage } from "@/features/auth/hooks/turnstile/errors"

describe("authErrorMessage", () => {
  it.each([
    ["invalid_credentials", "Invalid email or password."],
    ["email_taken", "An account with this email or username already exists."],
    ["captcha_failed", "Verification failed. Retry to continue."],
    ["service_unavailable", "Authentication is unavailable right now."],
    ["verification_failed", "We could not verify your social account."],
    ["email_unverified", "Use a social account with a verified email address."],
    ["provider_linked", "This social account is already linked to another account."],
    ["email_mismatch", "Use a social account with the same email as your account."],
    ["session_expired", "Your session expired. Sign in again and retry."],
    ["invalid_argument", "That link request was invalid. Try again."],
    ["unknown", "Something went wrong. Please try again."],
  ])("maps %s", (code, message) => {
    expect(authErrorMessage(code)).toBe(message)
  })

  it.each([undefined, null, "", "nope"])("falls back to unknown for %j", (code) => {
    expect(authErrorMessage(code)).toBe("Something went wrong. Please try again.")
  })
})

describe("turnstileErrorMessage", () => {
  it("reports configuration problems before any error code", () => {
    expect(turnstileErrorMessage(null, false)).toBe("Human verification is unavailable right now.")
    expect(turnstileErrorMessage("expired", false)).toBe("Human verification is unavailable right now.")
  })

  it("returns null when configured with no error", () => {
    expect(turnstileErrorMessage(null, true)).toBeNull()
    expect(turnstileErrorMessage("", true)).toBeNull()
  })

  it.each([
    ["expired", "Verification expired. Retry to continue."],
    ["timeout", "Verification timed out. Retry to continue."],
    ["unsupported", "Your browser could not load human verification."],
    ["config", "Human verification is unavailable right now."],
    ["whatever", "Verification failed. Retry to continue."],
  ])("maps %s", (code, message) => {
    expect(turnstileErrorMessage(code, true)).toBe(message)
  })
})
