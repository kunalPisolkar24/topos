import type { UsersServiceError } from "./errors"

export interface RegisterInput {
  email: string
  password: string
  firstName: string
  lastName: string
}

export interface LoginInput {
  email: string
  password: string
}

export interface UpdateProfileInput {
  firstName: string
  lastName: string
}

export interface WithAuthOptions {
  onUsersError?: (error: UsersServiceError) => Response | null
}
