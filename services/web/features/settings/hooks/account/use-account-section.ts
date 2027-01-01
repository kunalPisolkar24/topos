"use client"

import { useState } from "react"
import { useSearchParams } from "next/navigation"

import { authErrorMessage } from "@/features/auth/errors"
import type { UseAccountSectionReturn } from "@/features/settings/hooks/account/interfaces"
import { useLogout } from "@/features/settings/hooks/use-logout"

export function useAccountSection(): UseAccountSectionReturn {
  const searchParams = useSearchParams()
  const logout = useLogout()
  // Captured once on mount so stripping link_error from the URL does not
  // clear it; unmounting on tab change discards it.
  const [linkError] = useState<string | null>(() => {
    const linkErrorParam = searchParams.get("link_error")
    if (!linkErrorParam) return null
    return authErrorMessage(linkErrorParam)
  })

  return {
    linkError,
    onSignOutAll: logout.logoutAll,
    isSigningOutAll: logout.isPending,
    signOutAllErrorMessage: logout.errorMessage,
  }
}
