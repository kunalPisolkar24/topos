import type { UserSession } from "@/features/settings/interfaces"

function capitalize(value: string): string {
  return value.charAt(0).toUpperCase() + value.slice(1)
}

export function deviceLabel(session: UserSession): string {
  const deviceType = session.deviceType ? capitalize(session.deviceType) : ""
  const parts = [deviceType, session.os, session.browser].filter(Boolean)
  return parts.length > 0 ? parts.join(" · ") : "Unknown device"
}
