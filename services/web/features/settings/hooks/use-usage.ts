"use client"

import { useQuery, useQueryClient } from "@tanstack/react-query"

import { fetchAuthedJson } from "@/features/settings/services/query-fetcher"
import type { UsageResponse, UseUsageReturn } from "@/features/settings/hooks/interfaces"
import type { Usage } from "@/lib/users/types"

export function useUsage(): UseUsageReturn {
  const queryClient = useQueryClient()

  const query = useQuery({
    queryKey: ["usage"],
    staleTime: 60_000,
    queryFn: (): Promise<Usage> =>
      fetchAuthedJson<UsageResponse>("/api/usage", queryClient).then((data) => data.usage),
  })

  return {
    usage: query.data ?? null,
    isPending: query.isPending,
    error: query.error,
    refetch: () => void query.refetch(),
    isRefetching: query.isFetching,
  }
}
