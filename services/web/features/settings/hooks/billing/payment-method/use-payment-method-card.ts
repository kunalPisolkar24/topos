"use client"

import type { UsePaymentMethodCardReturn } from "@/features/settings/hooks/billing/payment-method/interfaces"
import { usePaymentMethods } from "@/features/settings/hooks/billing/payment-method/use-payment-methods"
import { usePaymentMethodUpdate } from "@/features/settings/hooks/billing/payment-method/use-payment-method-update"
import { describeMethod } from "@/features/settings/utils/billing/describe-payment-method"
import { paymentMethodSignature } from "@/features/settings/utils/billing/payment-method-signature"
import { useSubscription } from "@/features/upgrade/hooks/use-subscription"

export function usePaymentMethodCard(): UsePaymentMethodCardReturn {
  const { paymentMethods, isPending: methodsPending, error, refetch, isRefetching } =
    usePaymentMethods()
  const { subscription, isPending: subscriptionPending } = useSubscription({
    enabled: !methodsPending && !error,
  })

  const latest = paymentMethods[0] ?? null
  const canUpdate = subscription?.status === "active" || subscription?.status === "past_due"
  const { status, openUpdate } = usePaymentMethodUpdate({
    previousSignature: latest ? paymentMethodSignature(latest) : null,
  })
  const details = latest ? describeMethod(latest) : null

  return {
    details,
    isPending: methodsPending || (!error && subscriptionPending),
    error,
    refetch,
    isRefetching,
    canUpdate,
    status,
    openUpdate,
  }
}
