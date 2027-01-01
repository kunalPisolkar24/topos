import type { ReactNode } from "react"

export interface UpgradeHeaderProps {
  onBack: () => void
}

export interface UpgradeShellProps {
  children: ReactNode
}

export interface UpgradeErrorStateProps {
  onRetry: () => void
}
