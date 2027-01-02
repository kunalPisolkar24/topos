export interface AuthCredentials {
  email?: unknown
  password?: unknown
  confirmPassword?: unknown
  username?: unknown
  firstName?: unknown
  lastName?: unknown
  intent?: unknown
  turnstileToken?: unknown
}

export interface AuthenticatedUser {
  id: string
  email: string
  name: string
  image?: string | null
  sessionId: string
}

export interface OAuthAccount {
  provider?: string | null
  id_token?: string | null
  access_token?: string | null
}
