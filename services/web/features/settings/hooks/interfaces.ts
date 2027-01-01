import type { UserProfile } from "@/features/settings/interfaces"

export interface MeResponse {
  user: UserProfile
}

export interface UseMeOptions {
  enabled?: boolean
}

export interface UseLogoutReturn {
  logout: () => void
  logoutAll: () => void
  isPending: boolean
  errorMessage: string | null
}
