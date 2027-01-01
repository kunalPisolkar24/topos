import type { UserSession } from "@/features/settings/interfaces"

export interface SignOutControlsProps {
  onSignOutAll: () => void
  isPending: boolean
  errorMessage: string | null
}

export interface SessionRowProps {
  session: UserSession
  onRevoke: (session: UserSession) => void
  isRevoking: boolean
  onSignOut: () => void
  isSigningOut: boolean
}
