export type CallStatus = "success" | "error"

export type DownstreamTarget = "users" | "document-parser"

export type AuthFailureReason =
  | "invalid_credentials"
  | "email_taken"
  | "verification_failed"
  | "email_mismatch"
  | "email_unverified"
  | "provider_linked"
  | "invalid_argument"
  | "session_expired"
  | "service_unavailable"
  | "turnstile_rejected"
  | "turnstile_unavailable"

export type SpanHandle = {
  end: (status: CallStatus) => void
}
