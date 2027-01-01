"use client"

import type { UsePaymentAddressReturn } from "@/features/settings/hooks/billing/payment-address/interfaces"
import { useSubscription } from "@/features/upgrade/hooks/use-subscription"

export function usePaymentAddress(): UsePaymentAddressReturn {
  const { subscription, isPending, error, refetch, isRefetching } = useSubscription()

  return {
    subscription: subscription ?? null,
    address: subscription?.address ?? null,
    isPending,
    error,
    refetch: () => void refetch(),
    isRefetching,
  }
}
