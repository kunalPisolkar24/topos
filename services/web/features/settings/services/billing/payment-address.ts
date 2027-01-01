import type { QueryClient } from "@tanstack/react-query"

import type { PaymentAddressFormValues } from "@/features/settings/schemas/types"
import { fetchAuthedJson } from "@/features/settings/services/query-fetcher"
import type { UpdatePaymentAddressResponse } from "@/features/settings/services/billing/interfaces"
import type { Subscription } from "@/lib/users/types"

export async function updatePaymentAddress(
  queryClient: QueryClient,
  values: PaymentAddressFormValues,
): Promise<Subscription> {
  const data = await fetchAuthedJson<UpdatePaymentAddressResponse>(
    "/api/subscription/address",
    queryClient,
    {
      method: "PATCH",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(values),
    },
  )
  return data.subscription
}
