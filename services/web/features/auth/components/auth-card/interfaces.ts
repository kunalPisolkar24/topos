import type { ReactNode } from "react"

import type { UseSocialAuthReturn } from "@/features/auth/hooks/auth-card/interfaces"

export interface AuthCardProps {
  label: string
  title: string
  backHref: string
  backLabel: string
  children: ReactNode
  callbackUrl?: string
}

export interface AuthHeaderProps {
  label: string
  title: string
}

export interface AuthFooterProps {
  label: string
  href: string
}

export interface SocialButtonsProps {
  social: UseSocialAuthReturn
}
