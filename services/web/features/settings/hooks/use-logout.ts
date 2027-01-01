"use client"

import { useMutation, useQueryClient } from "@tanstack/react-query"
import { signOut } from "next-auth/react"

import { LOGOUT_ERROR } from "@/features/settings/hooks/errors"
import type { UseLogoutReturn } from "@/features/settings/hooks/interfaces"

const LOGOUT_ENDPOINTS = {
  logout: "/api/session/logout",
  logoutAll: "/api/session/logout-all",
} as const

export function useLogout(): UseLogoutReturn {
  const queryClient = useQueryClient()

  async function revoke(endpoint: string): Promise<void> {
    try {
      const response = await fetch(endpoint, { method: "POST" })
      // 401 means the users-service session is already gone or expired;
      // the local sign-out below is all that remains to do.
      if (!response.ok && response.status !== 401) throw new Error(LOGOUT_ERROR)
    } finally {
      queryClient.removeQueries()
      await signOut({ callbackUrl: "/login" })
    }
  }

  const logout = useMutation({ mutationFn: () => revoke(LOGOUT_ENDPOINTS.logout), retry: false })
  const logoutAll = useMutation({ mutationFn: () => revoke(LOGOUT_ENDPOINTS.logoutAll), retry: false })

  return {
    logout: logout.mutate,
    logoutAll: logoutAll.mutate,
    isPending: logout.isPending || logoutAll.isPending,
    errorMessage: (logout.error ?? logoutAll.error)?.message ?? null,
  }
}
