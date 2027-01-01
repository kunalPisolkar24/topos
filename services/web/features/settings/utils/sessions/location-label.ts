import type { UserSession } from "@/features/settings/interfaces"

function formatIpAddress(ipAddress: string): string {
  if (ipAddress === "::1") return "127.0.0.1"

  const mappedPrefix = "::ffff:"
  if (ipAddress.startsWith(mappedPrefix)) {
    const ipv4 = ipAddress.slice(mappedPrefix.length)
    if (ipv4.includes(".")) return ipv4
  }

  return ipAddress
}

export function locationLabel(session: UserSession): string {
  const place = [session.city, session.countryCode].filter(Boolean).join(", ")
  const ipAddress = session.ipAddress ? formatIpAddress(session.ipAddress) : ""
  return [place, ipAddress].filter(Boolean).join(" · ")
}
