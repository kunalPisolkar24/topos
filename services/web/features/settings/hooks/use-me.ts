"use client"

import { useQuery, useQueryClient } from "@tanstack/react-query"
import type { UseQueryResult } from "@tanstack/react-query"

import { fetchAuthedJson } from "@/features/settings/services/query-fetcher"
import type { MeResponse, UseMeOptions } from "@/features/settings/hooks/interfaces"
import type { UserProfile } from "@/features/settings/interfaces"

export function useMe({ enabled = true }: UseMeOptions = {}): UseQueryResult<UserProfile> {
  const queryClient = useQueryClient()

  return useQuery({
    queryKey: ["me"],
    staleTime: Infinity,
    enabled,
    queryFn: (): Promise<UserProfile> =>
      fetchAuthedJson<MeResponse>("/api/me", queryClient).then((data) => data.user),
  })
}
