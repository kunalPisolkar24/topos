"use client"

import { useCallback, useEffect, useRef, useState } from "react"
import { useQueryClient } from "@tanstack/react-query"

import { toast } from "@/components/ui/toast"
import { ACTIVATION_TEXT } from "@/features/upgrade/hooks/checkout/errors"
import type {
  UseCheckoutActivationOptions,
  UseCheckoutActivationReturn,
} from "@/features/upgrade/hooks/checkout/interfaces"
import { useSubscription } from "@/features/upgrade/hooks/use-subscription"
import { activateCheckout } from "@/features/upgrade/services/checkout-activation"

export function useCheckoutActivation({
  onActivated,
}: UseCheckoutActivationOptions): UseCheckoutActivationReturn {
  const queryClient = useQueryClient()
  const { refetch: refetchSubscription } = useSubscription({ enabled: false })
  const [isActivating, setIsActivating] = useState(false)
  const activatingRef = useRef(false)
  const onActivatedRef = useRef(onActivated)

  useEffect(() => {
    onActivatedRef.current = onActivated
  }, [onActivated])

  const activate = useCallback(async () => {
    setIsActivating(true)
    await activateCheckout({
      queryClient,
      refetchSubscription,
      onActivated: () => onActivatedRef.current(),
    })
  }, [queryClient, refetchSubscription])

  const handleCheckoutCompleted = useCallback(() => {
    if (activatingRef.current) return
    activatingRef.current = true

    const activation = activate()
    const tracked = toast.promise(activation, {
      loading: {
        title: ACTIVATION_TEXT.startedTitle,
        description: ACTIVATION_TEXT.startedDescription,
        type: "loading",
      },
      success: {
        title: ACTIVATION_TEXT.successTitle,
        description: ACTIVATION_TEXT.successDescription,
        type: "success",
      },
      error: {
        title: ACTIVATION_TEXT.slowTitle,
        description: ACTIVATION_TEXT.slowDescription,
        type: "warning",
      },
    })
    void tracked.catch(() => undefined)
    void activation.then(
      () => {
        activatingRef.current = false
        setIsActivating(false)
      },
      () => {
        activatingRef.current = false
        setIsActivating(false)
      },
    )
  }, [activate])

  const handleCheckoutClosed = useCallback(() => {
    if (activatingRef.current) return
    setIsActivating(false)
  }, [])

  return { handleCheckoutCompleted, handleCheckoutClosed, isActivating }
}
