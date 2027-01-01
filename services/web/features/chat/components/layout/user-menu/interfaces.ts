import type { ButtonHTMLAttributes, ReactNode, Ref } from "react"

import type { UseUserMenuReturn } from "@/features/chat/hooks/layout/user-menu/interfaces"
import type { UserMenuPresentation } from "@/features/chat/hooks/layout/user-menu/types"

export interface UserMenuProps {
  collapsed?: boolean
  onNavigate?: () => void
}

export interface UserMenuTriggerProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  collapsed: boolean
  isAuthenticated: boolean
  userName: string
  userEmail: string
  userImage?: string
  avatarAltName: string
  initials: string
  ref?: Ref<HTMLButtonElement>
}

export interface UserMenuIdentityProps {
  userName: string
  userEmail: string
}

export interface UpgradePlanMenuItemProps {
  presentation: UserMenuPresentation
  visible: boolean
  onSelect: () => void
}

export interface DrawerMenuRowProps {
  disabled?: boolean
  onClick: () => void
  children: ReactNode
}

export interface UserMenuDrawerProps {
  menu: UseUserMenuReturn
}

export interface UserMenuDropdownProps {
  menu: UseUserMenuReturn
  collapsed: boolean
}
