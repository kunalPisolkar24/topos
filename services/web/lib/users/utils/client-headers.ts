import type { ClientInfo } from "../types"

export function clientHeaders(info?: ClientInfo): Record<string, string> {
  const headers: Record<string, string> = {}
  if (info?.ipAddress) headers["X-Client-IP"] = info.ipAddress
  if (info?.userAgent) headers["X-Client-User-Agent"] = info.userAgent
  return headers
}
