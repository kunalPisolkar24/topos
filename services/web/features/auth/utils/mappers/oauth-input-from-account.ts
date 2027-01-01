import type { OAuthAccount } from "@/features/auth/services/interfaces"
import type { OAuthSignInInput } from "@/lib/users/types"

export function oauthInputFromAccount(account: OAuthAccount): OAuthSignInInput | null {
  return account.provider === "google" && account.id_token
    ? { provider: "google", idToken: account.id_token }
    : account.provider === "github" && account.access_token
      ? { provider: "github", accessToken: account.access_token }
      : null
}
