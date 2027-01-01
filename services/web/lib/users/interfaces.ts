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

export interface UpdatePaymentAddressInput {
  firstLine: string
  secondLine: string
  region: string
  city: string
  postalCode: string
  countryCode: string
}

export type SubscriptionEffectiveTiming = "immediately" | "next_billing_period"

export type SubscriptionOnResume = "start_new_billing_period" | "continue_existing_billing_period"

export interface CancelSubscriptionInput {
  effectiveFrom: SubscriptionEffectiveTiming
}

export interface PauseSubscriptionInput {
  effectiveFrom: SubscriptionEffectiveTiming
  resumeAt?: string
  onResume?: SubscriptionOnResume
}

export type ResumeSubscriptionInput =
  | { immediately: true; onResume?: SubscriptionOnResume }
  | { immediately?: false; at: string; onResume?: SubscriptionOnResume }

export interface ListTransactionsInput {
  offset: number
  pageSize: number
  statuses?: string[]
  billedFrom?: string | null
  billedTo?: string | null
  invoiceContains?: string
}

export interface WithAuthOptions {
  onUsersError?: (error: UsersServiceError) => Response | null
}
