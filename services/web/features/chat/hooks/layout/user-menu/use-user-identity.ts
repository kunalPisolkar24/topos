"use client"

import { useSession } from "next-auth/react"

import type { UseUserIdentityReturn } from "@/features/chat/hooks/layout/user-menu/interfaces"
import { initialsFor } from "@/features/settings/utils/profile/initials-for"

export function useUserIdentity(): UseUserIdentityReturn {
  const { data: session, status } = useSession()
  const user = session?.user

  return {
    userName: user?.name ?? "Guest",
    userEmail: user?.email ?? "Not signed in",
    userImage: user?.image ?? undefined,
    avatarAltName: user?.name ?? "User",
    tooltipLabel: user?.name ?? "Account",
    initials: initialsFor(user?.name ?? ""),
    isAuthenticated: status === "authenticated" && Boolean(user),
  }
}
