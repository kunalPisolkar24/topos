import type { LoginInput, RegisterInput } from "../interfaces"
import type { AuthSession, AuthSessionWire, ClientInfo, OAuthSignInInput } from "../types"
import { clientHeaders } from "../utils/client-headers"
import { oauthBody } from "../utils/oauth-body"
import { toUsersServiceUser } from "../utils/to-user"
import { gql } from "./graphql"

const userFields = "id email username name firstName lastName avatarUrl emailVerified createdAt"
const authPayloadFields = `sessionId user { ${userFields} }`

function toAuthSession(payload: AuthSessionWire): AuthSession {
  return { sessionId: payload.sessionId, user: toUsersServiceUser(payload.user) }
}

export async function register(
  input: RegisterInput,
  clientInfo?: ClientInfo,
): Promise<AuthSession> {
  const data = await gql<{ register: AuthSessionWire }>(
    `mutation Register($input: RegisterInput!) { register(input: $input) { ${authPayloadFields} } }`,
    {
      input: {
        email: input.email,
        password: input.password,
        username: input.username,
        firstName: input.firstName,
        lastName: input.lastName,
      },
    },
    clientHeaders(clientInfo),
  )
  return toAuthSession(data.register)
}

export async function login(input: LoginInput, clientInfo?: ClientInfo): Promise<AuthSession> {
  const data = await gql<{ login: AuthSessionWire }>(
    `mutation Login($email: String!, $password: String!) { login(email: $email, password: $password) { ${authPayloadFields} } }`,
    { email: input.email, password: input.password },
    clientHeaders(clientInfo),
  )
  return toAuthSession(data.login)
}

export async function oauthSignIn(
  input: OAuthSignInInput,
  clientInfo?: ClientInfo,
): Promise<AuthSession> {
  const data = await gql<{ oauthSignIn: AuthSessionWire }>(
    `mutation OAuthSignIn($provider: OAuthProvider!, $idToken: String, $accessToken: String) { oauthSignIn(provider: $provider, idToken: $idToken, accessToken: $accessToken) { ${authPayloadFields} } }`,
    oauthBody(input),
    clientHeaders(clientInfo),
  )
  return toAuthSession(data.oauthSignIn)
}
