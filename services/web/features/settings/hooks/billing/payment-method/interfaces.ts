import type { PaymentMethodUpdateStatus } from "@/features/settings/hooks/billing/payment-method/types"
import type { PaymentMethod } from "@/lib/users/types"

export interface PaymentMethodDetails {
  title: string
  subtitle: string | null
}

export interface PaymentMethodUpdateActivationOptions {
  previousSignature: string | null
}

export interface UseOpenPaymentMethodUpdateOptions {
  isBusy: boolean
}

export interface UsePaymentMethodsReturn {
  paymentMethods: PaymentMethod[]
  isPending: boolean
  error: Error | null
  refetch: () => void
  isRefetching: boolean
}

export interface UseOpenPaymentMethodUpdateReturn {
  openUpdate: () => Promise<void>
  isOpening: boolean
  resetOpening: () => void
}

export interface UsePaymentMethodUpdateActivationReturn {
  handleCompleted: () => void
  handleClosed: () => void
  isUpdating: boolean
}

export interface UsePaymentMethodUpdateOptions {
  previousSignature: string | null
}

export interface UsePaymentMethodUpdateReturn {
  status: PaymentMethodUpdateStatus
  openUpdate: () => Promise<void>
}

export interface UsePaymentMethodCardReturn {
  details: PaymentMethodDetails | null
  isPending: boolean
  error: Error | null
  refetch: () => void
  isRefetching: boolean
  canUpdate: boolean
  status: PaymentMethodUpdateStatus
  openUpdate: () => Promise<void>
}
