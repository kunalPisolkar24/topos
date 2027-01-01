"use client"

import { useCallback, useRef, useState } from "react"
import { useQueryClient } from "@tanstack/react-query"
import { useTheme } from "next-themes"

import { toast } from "@/components/ui/toast"
import { PAYMENT_METHOD_UPDATE_TEXT } from "@/features/settings/hooks/billing/payment-method/errors"
import type {
  UseOpenPaymentMethodUpdateOptions,
  UseOpenPaymentMethodUpdateReturn,
} from "@/features/settings/hooks/billing/payment-method/interfaces"
import { createPaymentMethodUpdateTransaction } from "@/features/settings/services/billing/payment-methods"
import { notifyCheckoutLoadError } from "@/features/upgrade/hooks/checkout/errors"
import { openPaddleTransactionCheckout } from "@/features/upgrade/services/paddle"

export function useOpenPaymentMethodUpdate({
  isBusy,
}: UseOpenPaymentMethodUpdateOptions): UseOpenPaymentMethodUpdateReturn {
  const queryClient = useQueryClient()
  const { resolvedTheme } = useTheme()
  const [isOpening, setIsOpening] = useState(false)
  const openingRef = useRef(false)

  const resetOpening = useCallback(() => {
    openingRef.current = false
    setIsOpening(false)
  }, [])

  const openUpdate = useCallback(async () => {
    if (openingRef.current || isBusy) return
    openingRef.current = true
    setIsOpening(true)

    try {
      const transactionId = await createPaymentMethodUpdateTransaction(queryClient)
      const opened = await openPaddleTransactionCheckout({
        transactionId,
        theme: resolvedTheme === "dark" ? "dark" : "light",
      })
      if (!opened) {
        notifyCheckoutLoadError()
        resetOpening()
      }
    } catch {
      toast.add({
        title: PAYMENT_METHOD_UPDATE_TEXT.failedTitle,
        description: PAYMENT_METHOD_UPDATE_TEXT.failedDescription,
        type: "error",
      })
      resetOpening()
    }
  }, [isBusy, queryClient, resetOpening, resolvedTheme])

  return { openUpdate, isOpening, resetOpening }
}
