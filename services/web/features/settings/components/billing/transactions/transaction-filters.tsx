"use client"

import { Search01Icon } from "@hugeicons/core-free-icons"
import { useEffect, useRef, useState } from "react"

import { Input } from "@/components/ui/input"

import { TRANSACTION_SEARCH_DEBOUNCE_MS } from "./constants"
import { TransactionFilterMenu } from "./transaction-filter-menu"
import type { SearchInputProps, TransactionFiltersProps } from "./interfaces"

function SearchInput({ onSearchChange, disabled }: SearchInputProps) {
  const [value, setValue] = useState("")
  const isFirstReportRef = useRef(true)

  useEffect(() => {
    if (isFirstReportRef.current) {
      isFirstReportRef.current = false
      return
    }
    const timeout = setTimeout(() => {
      onSearchChange(value.trim())
    }, TRANSACTION_SEARCH_DEBOUNCE_MS)
    return () => clearTimeout(timeout)
  }, [value, onSearchChange])

  return (
    <Input
      icon={Search01Icon}
      value={value}
      onChange={(event) => setValue(event.target.value)}
      placeholder="Search invoice number"
      aria-label="Search invoice number"
      maxLength={100}
      disabled={disabled}
      className="w-full"
    />
  )
}

export function TransactionFilters({
  onSearchChange,
  resetNonce,
  statuses,
  onStatusesChange,
  billedFrom,
  onBilledFromChange,
  billedTo,
  onBilledToChange,
  disabled,
}: TransactionFiltersProps) {
  return (
    <div className="flex flex-col gap-3 lg:flex-row lg:flex-wrap lg:items-center">
      <div className="w-full lg:min-w-44 lg:flex-1">
        <SearchInput key={resetNonce} onSearchChange={onSearchChange} disabled={disabled} />
      </div>
      <TransactionFilterMenu
        statuses={statuses}
        onStatusesChange={onStatusesChange}
        billedFrom={billedFrom}
        onBilledFromChange={onBilledFromChange}
        billedTo={billedTo}
        onBilledToChange={onBilledToChange}
        disabled={disabled}
      />
    </div>
  )
}
