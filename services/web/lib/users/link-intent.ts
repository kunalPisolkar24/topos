import { LINK_INTENT_COOKIE, LINK_INTENT_MAX_AGE_SECONDS } from "./constants"
import type { OAuthProvider } from "./types"

export function isProvider(value: string | null): value is OAuthProvider {
  return value === "google" || value === "github"
}

export function encodeLinkIntent(provider: OAuthProvider, nowSeconds: number): string {
  return `${provider}.${nowSeconds + LINK_INTENT_MAX_AGE_SECONDS}`
}

export function readLinkIntent(
  cookieHeader: string | null | undefined,
  nowSeconds: number = Math.floor(Date.now() / 1000),
): OAuthProvider | null {
  if (!cookieHeader) return null

  const value = cookieHeader
    .split(";")
    .map((part) => part.trim())
    .find((part) => part.startsWith(`${LINK_INTENT_COOKIE}=`))
    ?.slice(LINK_INTENT_COOKIE.length + 1)
  if (!value) return null

  const [provider, expiresAt] = decodeURIComponent(value).split(".")
  if (!provider || !isProvider(provider)) return null

  const expiry = Number(expiresAt)
  if (!Number.isFinite(expiry) || expiry <= nowSeconds) return null

  return provider
}
