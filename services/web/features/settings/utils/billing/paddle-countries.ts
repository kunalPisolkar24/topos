const countryNames = new Intl.DisplayNames(["en"], { type: "region" })

// Paddle-supported two-letter country codes, from Paddle's API reference
// (Countries / Address country_code enum). Paddle rejects the remaining
// ISO codes (e.g. RU, BY, IR) as unsupported.
export const PADDLE_SUPPORTED_COUNTRY_CODES: readonly string[] = [
  "AD", "AE", "AG", "AI", "AL", "AM", "AO", "AR",
  "AS", "AT", "AU", "AW", "AX", "AZ", "BA", "BB",
  "BD", "BE", "BF", "BG", "BH", "BI", "BJ", "BL",
  "BM", "BN", "BO", "BQ", "BR", "BS", "BT", "BV",
  "BW", "BZ", "CA", "CC", "CG", "CH", "CI", "CK",
  "CL", "CM", "CN", "CO", "CR", "CV", "CW", "CX",
  "CY", "CZ", "DE", "DJ", "DK", "DM", "DO", "DZ",
  "EC", "EE", "EG", "EH", "ER", "ES", "ET", "FI",
  "FJ", "FK", "FM", "FO", "FR", "GA", "GB", "GD",
  "GE", "GF", "GG", "GH", "GI", "GL", "GM", "GN",
  "GP", "GQ", "GR", "GS", "GT", "GU", "GW", "GY",
  "HK", "HM", "HN", "HR", "HU", "ID", "IE", "IL",
  "IM", "IN", "IO", "IQ", "IS", "IT", "JE", "JM",
  "JO", "JP", "KE", "KG", "KH", "KI", "KM", "KN",
  "KR", "KW", "KY", "KZ", "LA", "LB", "LC", "LI",
  "LK", "LR", "LS", "LT", "LU", "LV", "MA", "MC",
  "MD", "ME", "MF", "MG", "MH", "MK", "MN", "MO",
  "MP", "MQ", "MR", "MS", "MT", "MU", "MV", "MW",
  "MX", "MY", "MZ", "NA", "NC", "NE", "NF", "NG",
  "NL", "NO", "NP", "NR", "NU", "NZ", "OM", "PA",
  "PE", "PF", "PG", "PH", "PK", "PL", "PM", "PN",
  "PR", "PS", "PT", "PW", "PY", "QA", "RE", "RO",
  "RS", "RW", "SA", "SB", "SC", "SE", "SG", "SH",
  "SI", "SJ", "SK", "SL", "SM", "SN", "SR", "ST",
  "SV", "SX", "SZ", "TC", "TD", "TF", "TG", "TH",
  "TJ", "TK", "TL", "TM", "TN", "TO", "TR", "TT",
  "TV", "TW", "TZ", "UA", "UG", "UM", "US", "UY",
  "UZ", "VA", "VC", "VG", "VI", "VN", "VU", "WF",
  "WS", "XK", "YT", "ZA", "ZM",
]

const supportedCountryCodes = new Set(PADDLE_SUPPORTED_COUNTRY_CODES)

export function isPaddleSupportedCountryCode(code: string): boolean {
  return supportedCountryCodes.has(code)
}

export const PADDLE_COUNTRY_OPTIONS = PADDLE_SUPPORTED_COUNTRY_CODES.map((code) => ({
  code,
  label: countryNames.of(code) ?? code,
})).sort((a, b) => a.label.localeCompare(b.label))

export type PaddleCountryOption = (typeof PADDLE_COUNTRY_OPTIONS)[number]

function normalizeForSearch(value: string): string {
  return value
    .normalize("NFD")
    .replace(/\p{M}/gu, "")
    .toLowerCase()
    .trim()
}

const SEARCHABLE_OPTIONS = PADDLE_COUNTRY_OPTIONS.map((option) => ({
  ...option,
  searchLabel: normalizeForSearch(option.label),
  searchCode: normalizeForSearch(option.code),
}))

export function searchPaddleCountries(
  query: string,
  limit = 3,
): PaddleCountryOption[] {
  const normalized = normalizeForSearch(query)
  if (!normalized) return []

  const ranked: { option: PaddleCountryOption; rank: number }[] = []
  for (const option of SEARCHABLE_OPTIONS) {
    let rank = -1
    if (option.searchCode === normalized) rank = 0
    else if (option.searchLabel.startsWith(normalized)) rank = 1
    else if (option.searchCode.startsWith(normalized)) rank = 2
    else if (option.searchLabel.includes(normalized)) rank = 3
    else if (option.searchCode.includes(normalized)) rank = 4
    if (rank >= 0) ranked.push({ option, rank })
  }

  return ranked
    .sort((a, b) => a.rank - b.rank || a.option.label.localeCompare(b.option.label))
    .slice(0, limit)
    .map((entry) => entry.option)
}

export function paddleCountryOptionForCode(
  code: string,
): PaddleCountryOption | null {
  return PADDLE_COUNTRY_OPTIONS.find((option) => option.code === code) ?? null
}
