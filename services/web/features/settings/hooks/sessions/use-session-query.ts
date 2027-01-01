"use client"

import { useQuery, useQueryClient } from "@tanstack/react-query"

import type { UserSession } from "@/features/settings/interfaces"
import type {
  SessionsResponse,
  UseSessionQueryReturn,
} from "@/features/settings/hooks/sessions/interfaces"
import { fetchAuthedJson } from "@/features/settings/services/query-fetcher"
import { toUserSession } from "@/features/settings/utils/sessions/to-user-session"

export function useSessionQuery(): UseSessionQueryReturn {
  const queryClient = useQueryClient()

  const query = useQuery({
    queryKey: ["sessions"],
    staleTime: 60_000,
    queryFn: async (): Promise<UserSession[]> => {
      const data = await fetchAuthedJson<SessionsResponse>("/api/sessions", queryClient)
      return data.sessions.map(toUserSession)
    },
  })

  return {
    sessions: query.data ?? [],
    isPending: query.isPending,
    error: query.error,
    refetch: () => {
      void query.refetch()
    },
    isRefetching: query.isFetching,
  }
}
