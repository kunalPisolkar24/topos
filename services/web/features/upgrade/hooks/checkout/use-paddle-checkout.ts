"use client"

import { useEffect } from "react"

import type {
  UsePaddleCheckoutOptions,
  UsePaddleCheckoutReturn,
} from "@/features/upgrade/hooks/checkout/interfaces"
import { useCheckoutActivation } from "@/features/upgrade/hooks/checkout/use-checkout-activation"
import { useOpenPaddleCheckout } from "@/features/upgrade/hooks/checkout/use-open-paddle-checkout"
import { usePaddleInitialization } from "@/features/upgrade/hooks/checkout/use-paddle-initialization"
import { registerCheckoutHandlers } from "@/features/upgrade/services/paddle"
import type { CheckoutStatus } from "@/features/upgrade/types"

export function usePaddleCheckout({
  onActivated,
  enabled,
}: UsePaddleCheckoutOptions): UsePaddleCheckoutReturn {
  const initStatus = usePaddleInitialization({ enabled })
  const activation = useCheckoutActivation({ onActivated })
  const { openCheckout } = useOpenPaddleCheckout()

  const { handleCheckoutCompleted, handleCheckoutClosed } = activation
  useEffect(() => {
    registerCheckoutHandlers({
      onCompleted: handleCheckoutCompleted,
      onClosed: handleCheckoutClosed,
    })
  }, [handleCheckoutCompleted, handleCheckoutClosed])

  const status: CheckoutStatus = activation.isActivating ? "activating" : initStatus

  return { status, openCheckout }
}
