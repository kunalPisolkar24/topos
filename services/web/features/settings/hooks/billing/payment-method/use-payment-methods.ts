"use client"

import { useQuery, useQueryClient } from "@tanstack/react-query"

import type { UsePaymentMethodsReturn } from "@/features/settings/hooks/billing/payment-method/interfaces"
import { fetchPaymentMethods } from "@/features/settings/services/billing/payment-methods"
import type { PaymentMethod } from "@/lib/users/types"

export function usePaymentMethods(): UsePaymentMethodsReturn {
  const queryClient = useQueryClient()

  const query = useQuery({
    queryKey: ["payment-methods"],
    staleTime: Infinity,
    queryFn: (): Promise<PaymentMethod[]> => fetchPaymentMethods(queryClient),
  })

  return {
    paymentMethods: query.data ?? [],
    isPending: query.isPending,
    error: query.error,
    refetch: () => void query.refetch(),
    isRefetching: query.isFetching,
  }
}
