"use client"

import { keepPreviousData, useQuery, useQueryClient } from "@tanstack/react-query"

import type {
  TransactionsResponse,
  UseTransactionsOptions,
  UseTransactionsReturn,
} from "@/features/settings/hooks/billing/transactions/interfaces"
import { fetchAuthedJson } from "@/features/settings/services/query-fetcher"
import { endOfDayExclusiveISO, startOfDayISO } from "@/features/settings/utils/date-key"

export function useTransactions({
  filters,
  pagination,
  enabled = true,
}: UseTransactionsOptions): UseTransactionsReturn {
  const queryClient = useQueryClient()

  const query = useQuery({
    queryKey: [
      "transactions",
      filters.invoiceContains,
      filters.statuses.join(","),
      filters.billedFrom,
      filters.billedTo,
      pagination.pageIndex,
      pagination.pageSize,
    ],
    staleTime: 60_000,
    enabled,
    placeholderData: keepPreviousData,
    queryFn: async (): Promise<TransactionsResponse> => {
      const params = new URLSearchParams({
        offset: String(pagination.pageIndex * pagination.pageSize),
        pageSize: String(pagination.pageSize),
      })
      filters.statuses.forEach((status) => params.append("statuses", status))
      const invoiceContains = filters.invoiceContains.trim()
      if (invoiceContains) params.set("invoiceContains", invoiceContains)
      if (filters.billedFrom) params.set("billedFrom", startOfDayISO(filters.billedFrom))
      if (filters.billedTo) params.set("billedTo", endOfDayExclusiveISO(filters.billedTo))
      return fetchAuthedJson<TransactionsResponse>(
        `/api/transactions?${params.toString()}`,
        queryClient,
      )
    },
  })

  return {
    transactions: query.data?.transactions ?? [],
    totalCount: query.data?.totalCount ?? 0,
    isPending: query.isPending,
    error: query.error,
    refetch: () => void query.refetch(),
    isRefetching: query.isFetching,
  }
}
