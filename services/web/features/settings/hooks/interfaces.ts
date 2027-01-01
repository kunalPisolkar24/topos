import type { UserProfile } from "@/features/settings/interfaces"
import type { Usage } from "@/lib/users/types"

export interface MeResponse {
  user: UserProfile
}

export interface UsageResponse {
  usage: Usage
}

export interface UseMeOptions {
  enabled?: boolean
}

export interface UseUsageReturn {
  usage: Usage | null
  isPending: boolean
  error: Error | null
  refetch: () => void
  isRefetching: boolean
}

export interface UseLogoutReturn {
  logout: () => void
  logoutAll: () => void
  isPending: boolean
  errorMessage: string | null
}
