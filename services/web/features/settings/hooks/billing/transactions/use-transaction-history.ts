"use client"

import { useMemo } from "react"

import { transactionColumns } from "@/features/settings/components/billing/transactions/columns"
import type { UseTransactionHistoryReturn } from "@/features/settings/hooks/billing/transactions/interfaces"
import { useInvoiceDownload } from "@/features/settings/hooks/billing/transactions/use-invoice-download"
import { useTransactionFilters } from "@/features/settings/hooks/billing/transactions/use-transaction-filters"
import { useTransactionPagination } from "@/features/settings/hooks/billing/transactions/use-transaction-pagination"
import { useTransactions } from "@/features/settings/hooks/billing/transactions/use-transactions"

export function useTransactionHistory(): UseTransactionHistoryReturn {
  const pagination = useTransactionPagination()

  const filtersState = useTransactionFilters({
    onFiltersChanged: pagination.resetToFirstPage,
  })

  const { transactions, totalCount, isPending, error, refetch, isRefetching } = useTransactions({
    filters: filtersState.filters,
    pagination: { pageIndex: pagination.pageIndex, pageSize: pagination.pageSize },
    enabled: !filtersState.dateRangeInvalid && filtersState.statuses.length > 0,
  })
  const invoiceDownload = useInvoiceDownload()

  const columns = useMemo(
    () =>
      transactionColumns({
        onDownload: invoiceDownload.download,
        downloadingId: invoiceDownload.downloadingId,
      }),
    [invoiceDownload.download, invoiceDownload.downloadingId],
  )

  const pageCount = Math.max(1, Math.ceil(totalCount / pagination.pageSize))
  const rangeStart = totalCount === 0 ? 0 : pagination.pageIndex * pagination.pageSize + 1
  const rangeEnd = Math.min(totalCount, (pagination.pageIndex + 1) * pagination.pageSize)

  return {
    resetNonce: filtersState.resetNonce,
    statuses: filtersState.statuses,
    billedFrom: filtersState.billedFrom,
    billedTo: filtersState.billedTo,
    dateRangeInvalid: filtersState.dateRangeInvalid,
    hasActiveFilters: filtersState.hasActiveFilters,
    onSearchChange: filtersState.onSearchChange,
    onStatusesChange: filtersState.onStatusesChange,
    onBilledFromChange: filtersState.onBilledFromChange,
    onBilledToChange: filtersState.onBilledToChange,
    onResetFilters: filtersState.onResetFilters,
    transactions,
    totalCount,
    isPending,
    error,
    refetch,
    isRefetching,
    columns,
    pageIndex: pagination.pageIndex,
    pageSize: pagination.pageSize,
    pageCount,
    rangeStart,
    rangeEnd,
    onPaginationChange: pagination.onPaginationChange,
    onPageIndexChange: pagination.onPageIndexChange,
    onPageSizeChange: pagination.onPageSizeChange,
    downloadErrorMessage: invoiceDownload.downloadErrorMessage,
  }
}
