import type { PaymentAddressFormValues } from "@/features/settings/schemas/types"
import type { BillingAddress, Subscription } from "@/lib/users/types"

export interface UsePaymentAddressReturn {
  subscription: Subscription | null
  address: BillingAddress | null
  isPending: boolean
  error: Error | null
  refetch: () => void
  isRefetching: boolean
}

export interface UsePaymentAddressUpdateReturn {
  updateAddress: (
    values: PaymentAddressFormValues,
    options?: { onSuccess?: () => void },
  ) => void
  isUpdating: boolean
  errorMessage: string | null
  reset: () => void
}

export interface UsePaymentAddressCardReturn {
  lines: string[]
  address: BillingAddress | null
  canUpdate: boolean
  isPending: boolean
  error: Error | null
  refetch: () => void
  isRefetching: boolean
  isUpdateOpen: boolean
  setIsUpdateOpen: (open: boolean) => void
  openUpdate: () => void
  handleSubmit: (values: PaymentAddressFormValues) => void
  isUpdating: boolean
  errorMessage: string | null
}
