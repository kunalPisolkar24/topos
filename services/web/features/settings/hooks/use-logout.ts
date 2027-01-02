"use client"

import { useMutation, useQueryClient } from "@tanstack/react-query"
import { signOut } from "next-auth/react"

import { LOGOUT_ERROR } from "@/features/settings/hooks/errors"
import type { UseLogoutReturn } from "@/features/settings/hooks/interfaces"
import { logoutAllMutation, logoutMutation } from "@/features/settings/services/graphql-documents"
import { AuthedFetchError, gqlFetch } from "@/features/settings/services/query-fetcher"

export function useLogout(): UseLogoutReturn {
  const queryClient = useQueryClient()

  async function revoke(document: string): Promise<void> {
    try {
      await gqlFetch<boolean>(document, {}, queryClient)
    } catch (error) {
      if (error instanceof AuthedFetchError && error.code === "unauthenticated") {
        return
      }
      if (error instanceof AuthedFetchError) {
        throw new Error(LOGOUT_ERROR)
      }
      throw error
    } finally {
      queryClient.removeQueries()
      await signOut({ callbackUrl: "/login" })
    }
  }

  const logout = useMutation({ mutationFn: () => revoke(logoutMutation), retry: false })
  const logoutAll = useMutation({ mutationFn: () => revoke(logoutAllMutation), retry: false })

  return {
    logout: logout.mutate,
    logoutAll: logoutAll.mutate,
    isPending: logout.isPending || logoutAll.isPending,
    errorMessage: (logout.error ?? logoutAll.error)?.message ?? null,
  }
}
