"use client"

import { useQuery, useQueryClient } from "@tanstack/react-query"

import type {
  LinkedAccountsResponse,
  UseLinkedAccountsReturn,
} from "@/features/settings/hooks/account/interfaces"
import { useLinkOAuthAccount } from "@/features/settings/hooks/account/use-link-oauth-account"
import { fetchAuthedJson } from "@/features/settings/services/query-fetcher"
import type { LinkedAccount } from "@/lib/users/types"

export function useLinkedAccounts(): UseLinkedAccountsReturn {
  const queryClient = useQueryClient()
  const linking = useLinkOAuthAccount()

  const query = useQuery({
    queryKey: ["linked-accounts"],
    staleTime: Infinity,
    queryFn: (): Promise<LinkedAccount[]> =>
      fetchAuthedJson<LinkedAccountsResponse>("/api/linked-accounts", queryClient).then(
        (data) => data.accounts,
      ),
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
