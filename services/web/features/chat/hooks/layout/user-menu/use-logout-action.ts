"use client"

import type { UseLogoutActionReturn } from "@/features/chat/hooks/layout/user-menu/interfaces"
import { useLogout } from "@/features/settings/hooks/use-logout"

export function useLogoutAction(): UseLogoutActionReturn {
  const { logout, isPending } = useLogout()

  function signOut() {
    logout()
  }

  return { signOut, logoutPending: isPending }
}
