"use client"

import { useQuery, useQueryClient } from "@tanstack/react-query"

import type {
  SubscriptionApiResponse,
  UseSubscriptionOptions,
  UseSubscriptionReturn,
} from "@/features/upgrade/hooks/interfaces"
import { fetchAuthedJson } from "@/features/settings/services/query-fetcher"
import type { Subscription } from "@/lib/users/types"

export function useSubscription({
  enabled = true,
}: UseSubscriptionOptions = {}): UseSubscriptionReturn {
  const queryClient = useQueryClient()

  const query = useQuery({
    queryKey: ["subscription"],
    staleTime: 60_000,
    enabled,
    queryFn: (): Promise<Subscription | null> =>
      fetchAuthedJson<SubscriptionApiResponse>("/api/subscription", queryClient).then(
        (data) => data.subscription,
      ),
  })

  return {
    subscription: query.data ?? null,
    isPending: query.isPending,
    error: query.error,
    refetch: query.refetch,
    isRefetching: query.isFetching,
  }
}
