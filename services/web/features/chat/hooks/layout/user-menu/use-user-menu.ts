"use client"

import { useCallback, useState } from "react"

import { useTheme } from "next-themes"

import type {
  UseUserMenuOptions,
  UseUserMenuReturn,
} from "@/features/chat/hooks/layout/user-menu/interfaces"
import { useLogoutAction } from "@/features/chat/hooks/layout/user-menu/use-logout-action"
import { useMenuNavigation } from "@/features/chat/hooks/layout/user-menu/use-menu-navigation"
import { useUserIdentity } from "@/features/chat/hooks/layout/user-menu/use-user-identity"
import { useIsMobile } from "@/hooks/use-mobile"

export function useUserMenu(options?: UseUserMenuOptions): UseUserMenuReturn {
  const identity = useUserIdentity()
  const { setTheme, resolvedTheme } = useTheme()
  const logoutAction = useLogoutAction()
  const isMobile = useIsMobile()
  const [drawerOpen, setDrawerOpen] = useState(false)

  const closeDrawer = useCallback(() => setDrawerOpen(false), [])
  const navigation = useMenuNavigation({ onNavigate: options?.onNavigate, closeDrawer })

  const isDark = resolvedTheme === "dark"

  function signOutFromDrawer() {
    closeDrawer()
    logoutAction.signOut()
  }

  return {
    ...identity,
    isDark,
    isMobile: Boolean(isMobile),
    drawerOpen,
    setDrawerOpen,
    logoutPending: logoutAction.logoutPending,
    toggleTheme: () => setTheme(isDark ? "light" : "dark"),
    themeToggleLabel: isDark ? "Light mode" : "Dark mode",
    signOut: logoutAction.signOut,
    signOutFromDrawer,
    goToSettings: navigation.goToSettings,
    goToLogin: navigation.goToLogin,
    goToSettingsFromDrawer: navigation.goToSettingsFromDrawer,
    goToLoginFromDrawer: navigation.goToLoginFromDrawer,
  }
}
