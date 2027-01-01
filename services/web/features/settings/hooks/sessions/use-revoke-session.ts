"use client"

import { useMutation, useQueryClient } from "@tanstack/react-query"

import type { UserSession } from "@/features/settings/interfaces"
import type { UseRevokeSessionReturn } from "@/features/settings/hooks/sessions/interfaces"
import { fetchAuthedJson } from "@/features/settings/services/query-fetcher"

export function useRevokeSession(): UseRevokeSessionReturn {
  const queryClient = useQueryClient()

  const revokeMutation = useMutation({
    retry: false,
    mutationFn: async (target: UserSession): Promise<void> => {
      await fetchAuthedJson("/api/sessions/revoke", queryClient, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ sessionId: target.id }),
      })
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["sessions"] })
    },
  })

  return {
    revoke: revokeMutation.mutate,
    revokingId: revokeMutation.isPending ? (revokeMutation.variables?.id ?? null) : null,
    revokeError: revokeMutation.error,
  }
}
