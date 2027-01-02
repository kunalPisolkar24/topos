import { AUTH_PROCEDURES } from "../constants"
import type { LoginInput, RegisterInput } from "../interfaces"
import type { AuthSession, ClientInfo, OAuthSignInInput } from "../types"
import { clientHeaders } from "../utils/client-headers"
import { oauthBody } from "../utils/oauth-body"
import { call } from "./transport"

export function register(
  input: RegisterInput,
  clientInfo?: ClientInfo,
): Promise<AuthSession> {
  return call<AuthSession>(
    `${AUTH_PROCEDURES}/Register`,
    {
      email: input.email,
      password: input.password,
      username: input.username,
      firstName: input.firstName,
      lastName: input.lastName,
    },
    clientHeaders(clientInfo),
  )
}

export function login(
  input: LoginInput,
  clientInfo?: ClientInfo,
): Promise<AuthSession> {
  return call<AuthSession>(
    `${AUTH_PROCEDURES}/Login`,
    {
      email: input.email,
      password: input.password,
    },
    clientHeaders(clientInfo),
  )
}

export function oauthSignIn(input: OAuthSignInInput, clientInfo?: ClientInfo): Promise<AuthSession> {
  return call<AuthSession>(`${AUTH_PROCEDURES}/OAuthSignIn`, oauthBody(input), clientHeaders(clientInfo))
}
