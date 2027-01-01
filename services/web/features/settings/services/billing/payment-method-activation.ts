import type { QueryClient } from "@tanstack/react-query"

import { fetchPaymentMethods } from "@/features/settings/services/billing/payment-methods"
import { paymentMethodSignature } from "@/features/settings/utils/billing/payment-method-signature"
import { pollUntilEntitled } from "@/features/upgrade/services/activation-polling"

export async function activateUpdatedPaymentMethod(
  queryClient: QueryClient,
  previousSignature: string | null,
): Promise<void> {
  const updated = await pollUntilEntitled(async () => {
    const methods = await queryClient.fetchQuery({
      queryKey: ["payment-methods"],
      queryFn: () => fetchPaymentMethods(queryClient),
      staleTime: 0,
    })
    const latest = methods[0]
    return Boolean(latest) && paymentMethodSignature(latest) !== previousSignature
  })
  if (!updated) throw new Error("update-timeout")

  await queryClient.invalidateQueries({ queryKey: ["payment-methods"] })
  await queryClient.invalidateQueries({ queryKey: ["subscription"] })
  await queryClient.invalidateQueries({ queryKey: ["usage"] })
}
