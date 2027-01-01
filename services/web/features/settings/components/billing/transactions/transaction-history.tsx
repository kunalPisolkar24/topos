"use client"

import { ErrorPill } from "@/components/ui/error-pill"
import { Skeleton } from "@/components/ui/skeleton"
import { Spinner } from "@/components/ui/spinner"
import { useTransactionHistory } from "@/features/settings/hooks/billing/transactions/use-transaction-history"

import { TransactionEmptyState } from "./transaction-empty-state"
import { TransactionFilters as TransactionFiltersBar } from "./transaction-filters"
import { TransactionPagination } from "./transaction-pagination"
import { TransactionsTable } from "./transactions-table"

function TransactionsTableSkeleton() {
  return (
    <div aria-hidden="true" className="overflow-hidden rounded-md border">
      <div className="flex items-center gap-4 border-b px-4 py-3">
        <Skeleton className="h-3 flex-1" />
        <Skeleton className="h-3 flex-1" />
        <Skeleton className="h-3 flex-1" />
        <Skeleton className="h-3 w-10 shrink-0" />
      </div>
      {[1, 2, 3, 4].map((row) => (
        <div key={row} className="flex items-center gap-4 border-b px-4 py-3.5 last:border-b-0">
          <Skeleton className="h-4 flex-1" />
          <Skeleton className="h-5 flex-1" />
          <Skeleton className="h-4 flex-1" />
          <Skeleton className="size-8 shrink-0" />
        </div>
      ))}
    </div>
  )
}

export function TransactionHistory() {
  const {
    resetNonce,
    statuses,
    billedFrom,
    billedTo,
    dateRangeInvalid,
    hasActiveFilters,
    onSearchChange,
    onStatusesChange,
    onBilledFromChange,
    onBilledToChange,
    onResetFilters,
    transactions,
    totalCount,
    isPending,
    error,
    refetch,
    isRefetching,
    columns,
    pageIndex,
    pageSize,
    pageCount,
    rangeStart,
    rangeEnd,
    onPaginationChange,
    onPageIndexChange,
    onPageSizeChange,
    downloadErrorMessage,
  } = useTransactionHistory()

  return (
    <div className="rounded-xl border bg-card p-4 lg:p-6">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div className="space-y-1">
          <h3 className="text-base font-semibold">Transaction history</h3>
          <p className="text-sm text-muted-foreground">Your billed payments and invoices.</p>
        </div>
        {isRefetching && !isPending ? (
          <span className="flex items-center gap-1.5 text-xs text-muted-foreground">
            Updating...
            <Spinner className="size-3.5" />
          </span>
        ) : null}
      </div>

      <div className="mt-4 space-y-4">
        <TransactionFiltersBar
          onSearchChange={onSearchChange}
          resetNonce={resetNonce}
          statuses={statuses}
          onStatusesChange={onStatusesChange}
          billedFrom={billedFrom}
          onBilledFromChange={onBilledFromChange}
          billedTo={billedTo}
          onBilledToChange={onBilledToChange}
        />

        {dateRangeInvalid ? (
          <p role="alert" className="text-sm text-destructive">
            Start date must be before the end date.
          </p>
        ) : statuses.length === 0 ? (
          <TransactionEmptyState
            title="No statuses selected."
            description="Choose at least one status in Filters, or clear filters to see all."
            actionLabel="Clear filters"
            onAction={onResetFilters}
          />
        ) : isPending ? (
          <>
            <p role="status" className="sr-only">
              Loading transactions...
            </p>
            <TransactionsTableSkeleton />
          </>
        ) : error ? (
          <ErrorPill onRetry={refetch} isRetrying={isRefetching}>
            Unable to load transactions.
          </ErrorPill>
        ) : totalCount === 0 ? (
          <TransactionEmptyState
            title={hasActiveFilters ? "No transactions match your filters." : "No transactions yet."}
            description={
              hasActiveFilters
                ? "Try a different search or clear the filters."
                : "Payments for your subscription will appear here."
            }
            actionLabel={hasActiveFilters ? "Clear filters" : undefined}
            onAction={hasActiveFilters ? onResetFilters : undefined}
          />
        ) : (
          <>
            <TransactionsTable
              columns={columns}
              data={transactions}
              pageIndex={pageIndex}
              pageSize={pageSize}
              totalCount={totalCount}
              onPaginationChange={onPaginationChange}
              emptyState="No transactions found."
            />
            <TransactionPagination
              pageIndex={pageIndex}
              pageCount={pageCount}
              pageSize={pageSize}
              rangeStart={rangeStart}
              rangeEnd={rangeEnd}
              totalCount={totalCount}
              onPageIndexChange={onPageIndexChange}
              onPageSizeChange={onPageSizeChange}
            />
          </>
        )}

        {downloadErrorMessage ? (
          <p className="text-sm text-destructive">{downloadErrorMessage}</p>
        ) : null}
      </div>
    </div>
  )
}
