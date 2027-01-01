"use client"

import type { UseSessionsReturn } from "@/features/settings/hooks/sessions/interfaces"
import { useRevokeSession } from "@/features/settings/hooks/sessions/use-revoke-session"
import { useSessionQuery } from "@/features/settings/hooks/sessions/use-session-query"

export function useSessions(): UseSessionsReturn {
  const query = useSessionQuery()
  const revoke = useRevokeSession()

  return {
    sessions: query.sessions,
    isPending: query.isPending,
    error: query.error,
    refetch: query.refetch,
    isRefetching: query.isRefetching,
    revoke: revoke.revoke,
    revokingId: revoke.revokingId,
    revokeError: revoke.revokeError,
  }
}
