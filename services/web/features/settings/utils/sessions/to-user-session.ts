import type { UserSession } from "@/features/settings/interfaces"
import type { SessionSummary } from "@/lib/users/types"

export function toUserSession(summary: SessionSummary): UserSession {
  return {
    id: summary.id,
    createdAt: summary.createdAt ?? null,
    lastSeenAt: summary.lastSeenAt ?? null,
    expiresAt: summary.expiresAt ?? null,
    ipAddress: summary.ipAddress ?? "",
    browser: summary.browser ?? "",
    browserVersion: summary.browserVersion ?? "",
    os: summary.os ?? "",
    deviceType: summary.deviceType ?? "",
    countryCode: summary.countryCode ?? "",
    city: summary.city ?? "",
    current: summary.current ?? false,
  }
}
