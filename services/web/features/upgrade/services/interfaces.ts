import type { QueryClient } from "@tanstack/react-query"

import type { PaddleTheme } from "@/features/upgrade/services/types"
import type { Subscription } from "@/lib/users/types"

export interface CheckoutHandlers {
  onCompleted: () => void
  onClosed: () => void
}

export interface OpenTransactionCheckoutInput {
  transactionId: string
  theme: PaddleTheme
}

export interface OpenCheckoutInput {
  priceId: string
  email: string
  userId: string
  theme: PaddleTheme
}

export interface ActivateCheckoutInput {
  queryClient: QueryClient
  refetchSubscription: () => Promise<{ data: Subscription | null | undefined }>
  onActivated: () => void
}

export interface ActivationPollingOptions {
  intervalMs?: number
  timeoutMs?: number
}
