import type { QueryClient } from "@tanstack/react-query"

import type { SubscriptionManagementInput } from "@/features/settings/schemas/types"
import { fetchAuthedJson } from "@/features/settings/services/query-fetcher"
import type { SubscriptionManagementResponse } from "@/features/settings/services/billing/interfaces"
import type { Subscription } from "@/lib/users/types"

export async function submitSubscriptionManagement(
  queryClient: QueryClient,
  input: SubscriptionManagementInput,
): Promise<Subscription> {
  const data = await fetchAuthedJson<SubscriptionManagementResponse>(
    "/api/subscription/manage",
    queryClient,
    {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(input),
    },
  )
  return data.subscription
}
