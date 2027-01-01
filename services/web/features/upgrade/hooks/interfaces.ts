import type { PricingPlan } from "@/features/landing/interfaces"
import type { BillingCycle } from "@/features/landing/types"
import type { CheckoutCtaState } from "@/features/upgrade/interfaces"
import type { CheckoutStatus } from "@/features/upgrade/types"
import type { Subscription, Usage } from "@/lib/users/types"

export interface SubscriptionApiResponse {
  subscription: Subscription | null
}

export interface UseSubscriptionOptions {
  enabled?: boolean
}

export interface UseSubscriptionReturn {
  subscription: Subscription | null
  isPending: boolean
  error: Error | null
  refetch: () => Promise<{ data: Subscription | null | undefined }>
  isRefetching: boolean
}

export interface UseUpgradeViewReturn {
  usage: Usage | null
  isPending: boolean
  error: Error | null
  onRetry: () => void
  onBack: () => void
  checkoutStatus: CheckoutStatus
  openCheckout: (planId: string, billingCycle: BillingCycle) => Promise<void>
  ctaStateForPlan: (plan: PricingPlan) => CheckoutCtaState
  showComingSoonNote: boolean
}
