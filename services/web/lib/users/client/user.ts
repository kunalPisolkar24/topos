import type { UpdateProfileInput } from "../interfaces"
import type {
  LinkedAccount,
  LinkedAccountResponse,
  OAuthSignInInput,
  SessionSummary,
  UsersServiceUser,
  UsersServiceUserWire,
} from "../types"
import { oauthBody } from "../utils/oauth-body"
import { toLinkedAccounts } from "../utils/to-linked-accounts"
import { toUsersServiceUser } from "../utils/to-user"
import { gql, restGet } from "./graphql"

const userFields = "id email username name firstName lastName avatarUrl emailVerified createdAt"
const linkedAccountFields = "provider providerEmail connectedAt"
const sessionFields =
  "id createdAt lastSeenAt expiresAt ipAddress browser browserVersion os deviceType countryCode city current"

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

export async function listLinkedAccounts(sessionId: string): Promise<LinkedAccount[]> {
  const data = await gql<{ linkedAccounts: LinkedAccountResponse[] }>(
    `query LinkedAccounts { linkedAccounts { ${linkedAccountFields} } }`,
    {},
    sessionHeaders(sessionId),
  )
  return toLinkedAccounts(data.linkedAccounts)
}

export async function getMe(sessionId: string): Promise<UsersServiceUser> {
  const wire = await restGet<UsersServiceUserWire>("/api/v1/me", sessionHeaders(sessionId))
  return toUsersServiceUser(wire)
}

export async function updateProfile(
  sessionId: string,
  input: UpdateProfileInput,
): Promise<UsersServiceUser> {
  const data = await gql<{ updateProfile: UsersServiceUserWire }>(
    `mutation UpdateProfile($input: UpdateProfileInput!) { updateProfile(input: $input) { ${userFields} } }`,
    { input: { firstName: input.firstName, lastName: input.lastName } },
    sessionHeaders(sessionId),
  )
  return toUsersServiceUser(data.updateProfile)
}

export async function listSessions(
  sessionId: string,
): Promise<{ sessions: SessionSummary[] }> {
  const data = await gql<{ sessions: SessionSummary[] }>(
    `query Sessions { sessions { ${sessionFields} } }`,
    {},
    sessionHeaders(sessionId),
  )
  return { sessions: data.sessions }
}

export async function revokeSession(
  sessionId: string,
  targetSessionId: string,
): Promise<void> {
  await gql<{ revokeSession: boolean }>(
    "mutation RevokeSession($sessionId: ID!) { revokeSession(sessionId: $sessionId) }",
    { sessionId: targetSessionId },
    sessionHeaders(sessionId),
  )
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
