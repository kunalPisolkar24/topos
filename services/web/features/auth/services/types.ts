import type { LinkedAccount } from "@/lib/users/types"

export type LinkOAuthErrorKey =
  | "verification_failed"
  | "email_unverified"
  | "email_mismatch"
  | "provider_linked"
  | "invalid_argument"
  | "session_expired"
  | "service_unavailable"

export type LinkOAuthResult =
  | { ok: true; accounts: LinkedAccount[] }
  | { ok: false; key: LinkOAuthErrorKey }
