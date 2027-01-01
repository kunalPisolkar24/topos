import type { ColumnDef } from "@tanstack/react-table"

import type { DataTableFeatures } from "@/features/settings/components/billing/transactions/data-table-features"
import type {
  TransactionFilters,
  TransactionPaginationState,
} from "@/features/settings/components/billing/transactions/interfaces"
import type { PaymentTransaction } from "@/lib/users/types"

export interface TransactionsResponse {
  transactions: PaymentTransaction[]
  totalCount: number
  offset: number
  pageSize: number
}

export interface TransactionInvoiceResponse {
  url: string
  expiresAt: string | null
}

export interface UseTransactionSearchFilterOptions {
  onFiltersChanged: () => void
}

export interface UseTransactionSearchFilterReturn {
  resetNonce: number
  debouncedSearch: string
  onSearchChange: (value: string) => void
  resetSearch: () => void
}

export interface UseTransactionPaginationReturn {
  pageIndex: number
  pageSize: number
  onPaginationChange: (pagination: TransactionPaginationState) => void
  onPageIndexChange: (pageIndex: number) => void
  onPageSizeChange: (pageSize: number) => void
  resetToFirstPage: () => void
}

export interface UseTransactionsOptions {
  filters: TransactionFilters
  pagination: TransactionPaginationState
  enabled?: boolean
}

export interface UseTransactionsReturn {
  transactions: PaymentTransaction[]
  totalCount: number
  isPending: boolean
  error: Error | null
  refetch: () => void
  isRefetching: boolean
}

export interface UseTransactionFiltersOptions {
  onFiltersChanged: () => void
}

export interface UseTransactionFiltersReturn {
  resetNonce: number
  statuses: string[]
  billedFrom: string
  billedTo: string
  filters: TransactionFilters
  dateRangeInvalid: boolean
  hasActiveFilters: boolean
  onSearchChange: (value: string) => void
  onStatusesChange: (statuses: string[]) => void
  onBilledFromChange: (value: string) => void
  onBilledToChange: (value: string) => void
  onResetFilters: () => void
}

export interface UseTransactionFilterMenuReturn {
  open: boolean
  onOpenChange: (open: boolean) => void
  minDate: Date | undefined
}

export interface UseInvoiceDownloadReturn {
  download: (transaction: PaymentTransaction) => void
  downloadingId: string | null
  downloadErrorMessage: string | null
}

export interface UseTransactionHistoryReturn {
  resetNonce: number
  statuses: string[]
  billedFrom: string
  billedTo: string
  dateRangeInvalid: boolean
  hasActiveFilters: boolean
  onSearchChange: (value: string) => void
  onStatusesChange: (statuses: string[]) => void
  onBilledFromChange: (value: string) => void
  onBilledToChange: (value: string) => void
  onResetFilters: () => void
  transactions: PaymentTransaction[]
  totalCount: number
  isPending: boolean
  error: Error | null
  refetch: () => void
  isRefetching: boolean
  columns: ColumnDef<DataTableFeatures, PaymentTransaction>[]
  pageIndex: number
  pageSize: number
  pageCount: number
  rangeStart: number
  rangeEnd: number
  onPaginationChange: (pagination: TransactionPaginationState) => void
  onPageIndexChange: (pageIndex: number) => void
  onPageSizeChange: (pageSize: number) => void
  downloadErrorMessage: string | null
}
