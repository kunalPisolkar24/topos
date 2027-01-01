"use client"

import { useRouter } from "next/navigation"

import { LOGIN_ROUTE, SETTINGS_ROUTE, UPGRADE_ROUTE } from "@/features/chat/constants"
import type {
  UseMenuNavigationOptions,
  UseMenuNavigationReturn,
} from "@/features/chat/hooks/layout/user-menu/interfaces"

export function useMenuNavigation({
  onNavigate,
  closeDrawer,
}: UseMenuNavigationOptions): UseMenuNavigationReturn {
  const router = useRouter()

  function navigateTo(path: string, fromDrawer: boolean) {
    if (fromDrawer) {
      closeDrawer()
      onNavigate?.()
    }
    router.push(path)
  }

  function selectUpgrade() {
    navigateTo(UPGRADE_ROUTE, false)
  }

  function selectUpgradeFromDrawer() {
    navigateTo(UPGRADE_ROUTE, true)
  }

  function goToSettings() {
    navigateTo(SETTINGS_ROUTE, false)
  }

  function goToLogin() {
    navigateTo(LOGIN_ROUTE, false)
  }

  function goToSettingsFromDrawer() {
    navigateTo(SETTINGS_ROUTE, true)
  }

  function goToLoginFromDrawer() {
    navigateTo(LOGIN_ROUTE, true)
  }

  return {
    selectUpgrade,
    selectUpgradeFromDrawer,
    goToSettings,
    goToLogin,
    goToSettingsFromDrawer,
    goToLoginFromDrawer,
  }
}
