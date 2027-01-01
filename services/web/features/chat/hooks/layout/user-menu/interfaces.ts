import type { Dispatch, SetStateAction } from "react"

export interface UseUserIdentityReturn {
  userName: string
  userEmail: string
  userImage?: string
  avatarAltName: string
  tooltipLabel: string
  initials: string
  isAuthenticated: boolean
}

export interface UseLogoutActionReturn {
  signOut: () => void
  logoutPending: boolean
}

export interface UseUpgradeEligibilityReturn {
  showUpgrade: boolean
}

export interface UseMenuNavigationOptions {
  onNavigate?: () => void
  closeDrawer: () => void
}

export interface UseMenuNavigationReturn {
  selectUpgrade: () => void
  selectUpgradeFromDrawer: () => void
  goToSettings: () => void
  goToLogin: () => void
  goToSettingsFromDrawer: () => void
  goToLoginFromDrawer: () => void
}

export interface UseUserMenuOptions {
  onNavigate?: () => void
}

export interface UseUserMenuReturn {
  userName: string
  userEmail: string
  userImage?: string
  avatarAltName: string
  tooltipLabel: string
  initials: string
  isAuthenticated: boolean
  isDark: boolean
  isMobile: boolean
  drawerOpen: boolean
  setDrawerOpen: Dispatch<SetStateAction<boolean>>
  showUpgrade: boolean
  logoutPending: boolean
  toggleTheme: () => void
  themeToggleLabel: string
  signOut: () => void
  signOutFromDrawer: () => void
  selectUpgrade: () => void
  selectUpgradeFromDrawer: () => void
  goToSettings: () => void
  goToLogin: () => void
  goToSettingsFromDrawer: () => void
  goToLoginFromDrawer: () => void
}
