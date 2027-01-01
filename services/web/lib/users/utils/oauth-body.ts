import type { OAuthSignInInput } from "../types"

export function oauthBody(input: OAuthSignInInput): object {
  return input.provider === "google"
    ? { provider: "OAUTH_PROVIDER_GOOGLE", idToken: input.idToken }
    : { provider: "OAUTH_PROVIDER_GITHUB", accessToken: input.accessToken }
}
