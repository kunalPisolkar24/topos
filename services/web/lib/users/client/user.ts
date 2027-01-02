import type {
  LinkedAccount,
  LinkedAccountResponse,
  OAuthSignInInput,
  UsersServiceUser,
  UsersServiceUserWire,
} from "../types"
import { oauthBody } from "../utils/oauth-body"
import { toLinkedAccounts } from "../utils/to-linked-accounts"
import { toUsersServiceUser } from "../utils/to-user"
import { gql, restGet } from "./graphql"

const linkedAccountFields = "provider providerEmail connectedAt"

function sessionHeaders(sessionId: string): Record<string, string> {
  return { "X-Session-Id": sessionId }
}

export async function linkOAuthAccount(
  sessionId: string,
  input: OAuthSignInInput,
): Promise<LinkedAccount[]> {
  const data = await gql<{ linkOAuthAccount: LinkedAccountResponse[] }>(
    `mutation LinkOAuthAccount($provider: OAuthProvider!, $idToken: String, $accessToken: String) { linkOAuthAccount(provider: $provider, idToken: $idToken, accessToken: $accessToken) { ${linkedAccountFields} } }`,
    oauthBody(input),
    sessionHeaders(sessionId),
  )
  return toLinkedAccounts(data.linkOAuthAccount)
}

export async function getMe(sessionId: string): Promise<UsersServiceUser> {
  const wire = await restGet<UsersServiceUserWire>("/api/v1/me", sessionHeaders(sessionId))
  return toUsersServiceUser(wire)
}

export async function logout(sessionId: string): Promise<void> {
  await gql<{ logout: boolean }>("mutation Logout { logout }", {}, sessionHeaders(sessionId))
}

export async function logoutAll(sessionId: string): Promise<void> {
  await gql<{ logoutAll: boolean }>(
    "mutation LogoutAll { logoutAll }",
    {},
    sessionHeaders(sessionId),
  )
}
