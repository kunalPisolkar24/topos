"use client"

import { useCallback, useState } from "react"

import type {
  UseTransactionSearchFilterOptions,
  UseTransactionSearchFilterReturn,
} from "@/features/settings/hooks/billing/transactions/interfaces"

export function useTransactionSearchFilter({
  onFiltersChanged,
}: UseTransactionSearchFilterOptions): UseTransactionSearchFilterReturn {
  const [debouncedSearch, setDebouncedSearch] = useState("")
  const [resetNonce, setResetNonce] = useState(0)

  const handleDebouncedSearch = useCallback(
    (value: string) => {
      if (value === debouncedSearch) return
      setDebouncedSearch(value)
      onFiltersChanged()
    },
    [debouncedSearch, onFiltersChanged],
  )

  const resetSearch = useCallback(() => {
    setDebouncedSearch("")
    setResetNonce((current) => current + 1)
  }, [])

  return {
    resetNonce,
    debouncedSearch,
    onSearchChange: handleDebouncedSearch,
    resetSearch,
  }
}
