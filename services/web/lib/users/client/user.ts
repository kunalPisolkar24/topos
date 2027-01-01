import { USER_PROCEDURES } from "../constants"
import type { UpdateProfileInput } from "../interfaces"
import type {
  LinkedAccount,
  ListLinkedAccountsResponse,
  OAuthSignInInput,
  SessionSummary,
  UsersServiceUser,
} from "../types"
import { oauthBody } from "../utils/oauth-body"
import { toLinkedAccounts } from "../utils/to-linked-accounts"
import { call } from "./transport"

export async function linkOAuthAccount(
  sessionId: string,
  input: OAuthSignInInput,
): Promise<LinkedAccount[]> {
  const response = await call<ListLinkedAccountsResponse>(
    `${USER_PROCEDURES}/LinkOAuthAccount`,
    oauthBody(input),
    { "X-Session-Id": sessionId },
  )
  return toLinkedAccounts(response)
}

export async function listLinkedAccounts(sessionId: string): Promise<LinkedAccount[]> {
  const response = await call<ListLinkedAccountsResponse>(
    `${USER_PROCEDURES}/ListLinkedAccounts`,
    {},
    { "X-Session-Id": sessionId },
  )
  return toLinkedAccounts(response)
}

export function getMe(sessionId: string): Promise<UsersServiceUser> {
  return call<UsersServiceUser>(`${USER_PROCEDURES}/GetMe`, {}, {
    "X-Session-Id": sessionId,
  })
}

export function updateProfile(
  sessionId: string,
  input: UpdateProfileInput,
): Promise<UsersServiceUser> {
  return call<UsersServiceUser>(
    `${USER_PROCEDURES}/UpdateProfile`,
    { firstName: input.firstName, lastName: input.lastName },
    { "X-Session-Id": sessionId },
  )
}

export function listSessions(
  sessionId: string,
): Promise<{ sessions: SessionSummary[] }> {
  return call<{ sessions: SessionSummary[] }>(
    `${USER_PROCEDURES}/ListSessions`,
    {},
    { "X-Session-Id": sessionId },
  )
}

export function revokeSession(
  sessionId: string,
  targetSessionId: string,
): Promise<void> {
  return call<object>(
    `${USER_PROCEDURES}/RevokeSession`,
    { sessionId: targetSessionId },
    { "X-Session-Id": sessionId },
  ).then(() => undefined)
}

export async function logout(sessionId: string): Promise<void> {
  await call<object>(`${USER_PROCEDURES}/Logout`, {}, { "X-Session-Id": sessionId })
}

export async function logoutAll(sessionId: string): Promise<void> {
  await call<object>(`${USER_PROCEDURES}/LogoutAll`, {}, { "X-Session-Id": sessionId })
}
