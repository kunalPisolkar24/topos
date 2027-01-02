"use client"

import { useMutation, useQueryClient } from "@tanstack/react-query"

import type { UserSession } from "@/features/settings/interfaces"
import type { UseRevokeSessionReturn } from "@/features/settings/hooks/sessions/interfaces"
import { revokeSessionMutation } from "@/features/settings/services/graphql-documents"
import { gqlFetch } from "@/features/settings/services/query-fetcher"

export function useRevokeSession(): UseRevokeSessionReturn {
  const queryClient = useQueryClient()

  const revokeMutation = useMutation({
    retry: false,
    mutationFn: async (target: UserSession): Promise<void> => {
      await gqlFetch<boolean>(revokeSessionMutation, { sessionId: target.id }, queryClient)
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
