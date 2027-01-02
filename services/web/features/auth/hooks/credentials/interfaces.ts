import type { CredentialsAuthIntent } from "@/features/auth/hooks/credentials/types"

export interface CredentialsAuthValues {
  email: string
  password: string
  confirmPassword?: string
  username?: string
  firstName?: string
  lastName?: string
  turnstileToken: string
}

export interface UseCredentialsAuthOptions {
  intent: CredentialsAuthIntent
}

export interface UseCredentialsAuthReturn {
  submit: (values: CredentialsAuthValues) => void
  isPending: boolean
  errorMessage: string | null
}
