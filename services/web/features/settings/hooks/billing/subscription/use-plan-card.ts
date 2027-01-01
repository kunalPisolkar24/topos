"use client"

import { useMemo } from "react"

import type {
  UsePlanCardOptions,
  UsePlanCardReturn,
} from "@/features/settings/hooks/billing/subscription/interfaces"
import { useManageSubscriptionDialog } from "@/features/settings/hooks/billing/subscription/use-manage-subscription-dialog"
import { getSubscriptionDisplay } from "@/features/settings/utils/billing/subscription-state"
import { useSubscription } from "@/features/upgrade/hooks/use-subscription"

export function usePlanCard({ hasPremiumUsage }: UsePlanCardOptions): UsePlanCardReturn {
  const { subscription } = useSubscription()
  const manageDialog = useManageSubscriptionDialog({ subscription })

  const display = useMemo(
    () => getSubscriptionDisplay(subscription, hasPremiumUsage),
    [subscription, hasPremiumUsage],
  )

  return {
    subscription,
    display,
    onManageSubscription: manageDialog.onOpenManage,
    manageDialog,
  }
}
