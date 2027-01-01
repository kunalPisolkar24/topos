"use client"

import { useCallback, useState } from "react"

import { DEFAULT_TRANSACTION_PAGE_SIZE } from "@/features/settings/components/billing/transactions/constants"
import type { TransactionPaginationState } from "@/features/settings/components/billing/transactions/interfaces"
import type { UseTransactionPaginationReturn } from "@/features/settings/hooks/billing/transactions/interfaces"

export function useTransactionPagination(): UseTransactionPaginationReturn {
  const [pagination, setPagination] = useState<TransactionPaginationState>({
    pageIndex: 0,
    pageSize: DEFAULT_TRANSACTION_PAGE_SIZE,
  })

  const resetToFirstPage = useCallback(() => {
    setPagination((current) => ({ ...current, pageIndex: 0 }))
  }, [])

  function handlePaginationChange(next: TransactionPaginationState) {
    setPagination(next)
  }

  function handlePageIndexChange(pageIndex: number) {
    setPagination((current) => ({ ...current, pageIndex }))
  }

  function handlePageSizeChange(pageSize: number) {
    setPagination((current) => ({ ...current, pageSize, pageIndex: 0 }))
  }

  return {
    pageIndex: pagination.pageIndex,
    pageSize: pagination.pageSize,
    onPaginationChange: handlePaginationChange,
    onPageIndexChange: handlePageIndexChange,
    onPageSizeChange: handlePageSizeChange,
    resetToFirstPage,
  }
}
