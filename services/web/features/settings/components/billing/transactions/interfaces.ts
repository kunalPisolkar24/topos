import type { ColumnDef } from "@tanstack/react-table"
import type { ReactNode } from "react"

import type { PaymentTransaction } from "@/lib/users/types"

import type { DataTableFeatures } from "./data-table-features"

export interface TransactionFilters {
  invoiceContains: string
  statuses: string[]
  billedFrom: string
  billedTo: string
}

export interface TransactionPaginationState {
  pageIndex: number
  pageSize: number
}

export interface SearchInputProps {
  onSearchChange: (value: string) => void
  disabled?: boolean
}

export interface TransactionFiltersProps {
  onSearchChange: (value: string) => void
  resetNonce: number
  statuses: string[]
  onStatusesChange: (statuses: string[]) => void
  billedFrom: string
  onBilledFromChange: (value: string) => void
  billedTo: string
  onBilledToChange: (value: string) => void
  disabled?: boolean
}

export interface TransactionFilterMenuProps {
  statuses: string[]
  onStatusesChange: (statuses: string[]) => void
  billedFrom: string
  onBilledFromChange: (value: string) => void
  billedTo: string
  onBilledToChange: (value: string) => void
  disabled?: boolean
}

export interface TransactionDateRangePickerProps {
  billedFrom: string
  billedTo: string
  onChange: (billedFrom: string, billedTo: string) => void
  minDate?: Date
  disabled?: boolean
}

export interface TransactionStatusRowProps {
  id: string
  label: string
  checked: boolean
  onCheckedChange: () => void
}

export interface TransactionsTableProps {
  columns: ColumnDef<DataTableFeatures, PaymentTransaction>[]
  data: PaymentTransaction[]
  pageIndex: number
  pageSize: number
  totalCount: number
  onPaginationChange: (pagination: TransactionPaginationState) => void
  emptyState: ReactNode
}

export interface TransactionPaginationProps {
  pageIndex: number
  pageCount: number
  pageSize: number
  rangeStart: number
  rangeEnd: number
  totalCount: number
  onPageIndexChange: (pageIndex: number) => void
  onPageSizeChange: (pageSize: number) => void
}

export interface TransactionEmptyStateProps {
  title: string
  description: string
  actionLabel?: string
  onAction?: () => void
}

export interface InvoiceDownloadButtonProps {
  transaction: PaymentTransaction
  onDownload: (transaction: PaymentTransaction) => void
  isDownloading: boolean
}

export interface TransactionColumnsOptions {
  onDownload: (transaction: PaymentTransaction) => void
  downloadingId: string | null
}
