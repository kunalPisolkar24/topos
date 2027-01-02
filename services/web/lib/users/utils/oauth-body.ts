import type { OAuthSignInInput } from "../types"

export function oauthBody(input: OAuthSignInInput): Record<string, string> {
  return input.provider === "google"
    ? { provider: "GOOGLE", idToken: input.idToken }
    : { provider: "GITHUB", accessToken: input.accessToken }
}
