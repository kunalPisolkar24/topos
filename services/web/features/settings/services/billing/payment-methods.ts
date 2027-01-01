import type { QueryClient } from "@tanstack/react-query"

import { fetchAuthedJson } from "@/features/settings/services/query-fetcher"
import type { PaymentMethodsResponse } from "@/features/settings/services/billing/interfaces"
import type { PaymentMethod } from "@/lib/users/types"

export async function fetchPaymentMethods(queryClient: QueryClient): Promise<PaymentMethod[]> {
  const data = await fetchAuthedJson<PaymentMethodsResponse>("/api/payment-methods", queryClient)
  return data.paymentMethods
}

export async function createPaymentMethodUpdateTransaction(
  queryClient: QueryClient,
): Promise<string> {
  const data = await fetchAuthedJson<{ transactionId: string }>("/api/payment-methods", queryClient, {
    method: "POST",
  })
  return data.transactionId
}
