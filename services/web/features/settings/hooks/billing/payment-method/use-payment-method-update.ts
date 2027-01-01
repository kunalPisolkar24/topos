"use client"

import { useCallback, useEffect } from "react"

import type {
  UsePaymentMethodUpdateOptions,
  UsePaymentMethodUpdateReturn,
} from "@/features/settings/hooks/billing/payment-method/interfaces"
import type { PaymentMethodUpdateStatus } from "@/features/settings/hooks/billing/payment-method/types"
import { useOpenPaymentMethodUpdate } from "@/features/settings/hooks/billing/payment-method/use-open-payment-method-update"
import { usePaymentMethodUpdateActivation } from "@/features/settings/hooks/billing/payment-method/use-payment-method-update-activation"
import { registerTransactionCheckoutHandlers } from "@/features/upgrade/services/paddle"

export function usePaymentMethodUpdate({
  previousSignature,
}: UsePaymentMethodUpdateOptions): UsePaymentMethodUpdateReturn {
  const {
    handleCompleted: activationHandleCompleted,
    handleClosed: activationHandleClosed,
    isUpdating,
  } = usePaymentMethodUpdateActivation({ previousSignature })
  const { openUpdate, isOpening, resetOpening } = useOpenPaymentMethodUpdate({
    isBusy: isUpdating,
  })

  const handleCompleted = useCallback(() => {
    resetOpening()
    activationHandleCompleted()
  }, [activationHandleCompleted, resetOpening])

  const handleClosed = useCallback(() => {
    activationHandleClosed()
    resetOpening()
  }, [activationHandleClosed, resetOpening])

  useEffect(() => {
    registerTransactionCheckoutHandlers({ onCompleted: handleCompleted, onClosed: handleClosed })

    return () => registerTransactionCheckoutHandlers(null)
  }, [handleCompleted, handleClosed])

  const status: PaymentMethodUpdateStatus = isUpdating
    ? "updating"
    : isOpening
      ? "opening"
      : "idle"

  return { status, openUpdate }
}
