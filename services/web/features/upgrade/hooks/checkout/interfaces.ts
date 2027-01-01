import type { BillingCycle } from "@/features/landing/types"
import type { CheckoutStatus } from "@/features/upgrade/types"

export interface UsePaddleCheckoutOptions {
  onActivated: () => void
  enabled: boolean
}

export interface UsePaddleCheckoutReturn {
  status: CheckoutStatus
  openCheckout: (planId: string, billingCycle: BillingCycle) => Promise<void>
}

export interface UsePaddleInitializationOptions {
  enabled: boolean
}

export interface UseCheckoutActivationOptions {
  onActivated: () => void
}

export interface UseCheckoutActivationReturn {
  handleCheckoutCompleted: () => void
  handleCheckoutClosed: () => void
  isActivating: boolean
}

export interface UseOpenPaddleCheckoutReturn {
  openCheckout: (planId: string, billingCycle: BillingCycle) => Promise<void>
}
