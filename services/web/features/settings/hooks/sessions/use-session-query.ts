"use client"

import { useQuery, useQueryClient } from "@tanstack/react-query"

import type { UserSession } from "@/features/settings/interfaces"
import type { UseSessionQueryReturn } from "@/features/settings/hooks/sessions/interfaces"
import { sessionsQuery } from "@/features/settings/services/graphql-documents"
import { gqlFetch } from "@/features/settings/services/query-fetcher"
import { toUserSession } from "@/features/settings/utils/sessions/to-user-session"
import type { SessionSummary } from "@/lib/users/types"

export function useSessionQuery(): UseSessionQueryReturn {
  const queryClient = useQueryClient()

  const query = useQuery({
    queryKey: ["sessions"],
    staleTime: 60_000,
    queryFn: async (): Promise<UserSession[]> => {
      const sessions = await gqlFetch<SessionSummary[]>(sessionsQuery, {}, queryClient)
      return sessions.map(toUserSession)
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
