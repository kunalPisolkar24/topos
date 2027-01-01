"use client"

import { useMemo, useState } from "react"

import { TRANSACTION_STATUSES } from "@/features/settings/components/billing/transactions/constants"
import type { TransactionFilters } from "@/features/settings/components/billing/transactions/interfaces"
import type {
  UseTransactionFiltersOptions,
  UseTransactionFiltersReturn,
} from "@/features/settings/hooks/billing/transactions/interfaces"
import { useTransactionSearchFilter } from "@/features/settings/hooks/billing/transactions/use-transaction-search-filter"

export function useTransactionFilters({
  onFiltersChanged,
}: UseTransactionFiltersOptions): UseTransactionFiltersReturn {
  const search = useTransactionSearchFilter({ onFiltersChanged })
  const [statuses, setStatuses] = useState<string[]>([...TRANSACTION_STATUSES])
  const [billedFrom, setBilledFrom] = useState("")
  const [billedTo, setBilledTo] = useState("")

  const dateRangeInvalid = Boolean(billedFrom && billedTo && billedFrom >= billedTo)
  const hasActiveFilters =
    search.debouncedSearch !== "" ||
    statuses.length !== TRANSACTION_STATUSES.length ||
    billedFrom !== "" ||
    billedTo !== ""

  const filters = useMemo<TransactionFilters>(
    () => ({
      invoiceContains: search.debouncedSearch,
      statuses,
      billedFrom,
      billedTo,
    }),
    [search.debouncedSearch, statuses, billedFrom, billedTo],
  )

  function handleStatusesChange(next: string[]) {
    setStatuses(next)
    onFiltersChanged()
  }

  function handleBilledFromChange(value: string) {
    setBilledFrom(value)
    onFiltersChanged()
  }

  function handleBilledToChange(value: string) {
    setBilledTo(value)
    onFiltersChanged()
  }

  function resetFilters() {
    search.resetSearch()
    setStatuses([...TRANSACTION_STATUSES])
    setBilledFrom("")
    setBilledTo("")
    onFiltersChanged()
  }

  return {
    resetNonce: search.resetNonce,
    statuses,
    billedFrom,
    billedTo,
    filters,
    dateRangeInvalid,
    hasActiveFilters,
    onSearchChange: search.onSearchChange,
    onStatusesChange: handleStatusesChange,
    onBilledFromChange: handleBilledFromChange,
    onBilledToChange: handleBilledToChange,
    onResetFilters: resetFilters,
  }
}
