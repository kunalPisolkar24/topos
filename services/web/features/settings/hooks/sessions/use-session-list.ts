"use client"

import type { UseSessionListReturn } from "@/features/settings/hooks/sessions/interfaces"
import { useLogout } from "@/features/settings/hooks/use-logout"
import { useSessions } from "@/features/settings/hooks/sessions/use-sessions"

export function useSessionList(): UseSessionListReturn {
  const { sessions, isPending, error, refetch, isRefetching, revoke, revokingId, revokeError } =
    useSessions()
  const logout = useLogout()

  return {
    sessions,
    isPending,
    error,
    refetch,
    isRefetching,
    revoke,
    revokingId,
    revokeError,
    signOutCurrent: logout.logout,
    isSigningOut: logout.isPending,
    logoutErrorMessage: logout.errorMessage,
  }
}
