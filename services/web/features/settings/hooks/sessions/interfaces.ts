import type { UserSession } from "@/features/settings/interfaces"

export interface UseSessionQueryReturn {
  sessions: UserSession[]
  isPending: boolean
  error: Error | null
  refetch: () => void
  isRefetching: boolean
}

export interface UseRevokeSessionReturn {
  revoke: (session: UserSession) => void
  revokingId: string | null
  revokeError: Error | null
}

export interface UseSessionsReturn {
  sessions: UserSession[]
  isPending: boolean
  error: Error | null
  refetch: () => void
  isRefetching: boolean
  revoke: (session: UserSession) => void
  revokingId: string | null
  revokeError: Error | null
}

export interface UseSessionListReturn {
  sessions: UserSession[]
  isPending: boolean
  error: Error | null
  refetch: () => void
  isRefetching: boolean
  revoke: (session: UserSession) => void
  revokingId: string | null
  revokeError: Error | null
  signOutCurrent: () => void
  isSigningOut: boolean
  logoutErrorMessage: string | null
}
