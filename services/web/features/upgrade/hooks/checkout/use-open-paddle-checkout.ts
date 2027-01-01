"use client"

import { useCallback } from "react"
import { useTheme } from "next-themes"

import type { BillingCycle } from "@/features/landing/types"
import { useMe } from "@/features/settings/hooks/use-me"
import { notifyCheckoutLoadError } from "@/features/upgrade/hooks/checkout/errors"
import type { UseOpenPaddleCheckoutReturn } from "@/features/upgrade/hooks/checkout/interfaces"
import { openPaddleCheckout } from "@/features/upgrade/services/paddle"
import { publicEnv } from "@/lib/config/public-env"

const PREMIUM_PLAN_ID = "flare"

export function useOpenPaddleCheckout(): UseOpenPaddleCheckoutReturn {
  const { resolvedTheme } = useTheme()
  const { refetch: refetchMe } = useMe({ enabled: false })

  const openCheckout = useCallback(
    async (planId: string, billingCycle: BillingCycle) => {
      if (planId !== PREMIUM_PLAN_ID) return

      const { data: me } = await refetchMe()
      if (!me?.email || !me?.id) return

      const opened = await openPaddleCheckout({
        priceId: publicEnv.paddle.priceIds[billingCycle],
        email: me.email,
        userId: me.id,
        theme: resolvedTheme === "dark" ? "dark" : "light",
      })
      if (!opened) {
        notifyCheckoutLoadError()
      }
    },
    [refetchMe, resolvedTheme],
  )

  return { openCheckout }
}
