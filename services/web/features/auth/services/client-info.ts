import { headerValue } from "@/features/auth/utils/header-value"
import type { ClientInfo } from "@/lib/users/types"

// Extracts end-user IP/UA from an Auth.js callback request, mirroring the
// precedence the users service applies to forwarded headers.
export function clientInfoFromRequest(request: unknown): ClientInfo | undefined {
  if (!request || typeof request !== "object") return undefined
  const headers = (request as { headers?: unknown }).headers
  const forwardedFor = headerValue(headers, "x-forwarded-for")
  const ipAddress =
    headerValue(headers, "x-client-ip") ??
    forwardedFor?.split(",")[0]?.trim() ??
    headerValue(headers, "x-real-ip")
  const userAgent = headerValue(headers, "user-agent")
  if (!ipAddress && !userAgent) return undefined
  return { ipAddress, userAgent }
}
