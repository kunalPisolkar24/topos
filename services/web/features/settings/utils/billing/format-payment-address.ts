import type { BillingAddress } from "@/lib/users/types"

const countryNames = new Intl.DisplayNames(["en"], { type: "region" })

function countryName(countryCode: string): string {
  const code = countryCode.trim().toUpperCase()
  if (!code) return ""
  try {
    return countryNames.of(code) ?? code
  } catch {
    return code
  }
}

export function formatPaymentAddress(address: BillingAddress): string[] {
  const lines: string[] = []

  const firstLine = address.firstLine.trim()
  if (firstLine) lines.push(firstLine)

  const secondLine = address.secondLine.trim()
  if (secondLine) lines.push(secondLine)

  const cityRegion = [address.city.trim(), address.region.trim()]
    .filter(Boolean)
    .join(", ")
  const postalCode = address.postalCode.trim()
  const locality = postalCode
    ? cityRegion
      ? `${cityRegion} ${postalCode}`
      : postalCode
    : cityRegion
  const country = countryName(address.countryCode)
  const localityLine = [locality, country].filter(Boolean).join(", ")
  if (localityLine) lines.push(localityLine)

  return lines
}
