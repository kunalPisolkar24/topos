"use client"

import { useQuery, useQueryClient } from "@tanstack/react-query"

import type { UseLinkedAccountsReturn } from "@/features/settings/hooks/account/interfaces"
import { useLinkOAuthAccount } from "@/features/settings/hooks/account/use-link-oauth-account"
import { linkedAccountsQuery } from "@/features/settings/services/graphql-documents"
import { gqlFetch } from "@/features/settings/services/query-fetcher"
import type { LinkedAccount, LinkedAccountResponse } from "@/lib/users/types"
import { toLinkedAccounts } from "@/lib/users/utils/to-linked-accounts"

export function useLinkedAccounts(): UseLinkedAccountsReturn {
  const queryClient = useQueryClient()
  const linking = useLinkOAuthAccount()

  const query = useQuery({
    queryKey: ["linked-accounts"],
    staleTime: Infinity,
    queryFn: async (): Promise<LinkedAccount[]> => {
      const accounts = await gqlFetch<LinkedAccountResponse[]>(
        linkedAccountsQuery,
        {},
        queryClient,
      )
      return toLinkedAccounts(accounts)
    },
  })

  return {
    accounts: query.data ?? [],
    isPending: query.isPending,
    error: query.error,
    refetch: () => {
      void query.refetch()
    },
    isRefetching: query.isFetching,
    connectingProvider: linking.connectingProvider,
    link: linking.link,
  }
}
