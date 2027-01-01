import type { LinkedAccount, LinkedAccountResponse } from "../types"

export function toLinkedAccount(account: LinkedAccountResponse): LinkedAccount | null {
  const provider =
    account.provider === "OAUTH_PROVIDER_GOOGLE"
      ? "google"
      : account.provider === "OAUTH_PROVIDER_GITHUB"
        ? "github"
        : null
  if (!provider) return null
  return {
    provider,
    providerEmail: account.providerEmail ?? "",
    connectedAt: account.connectedAt ?? null,
  }
}
