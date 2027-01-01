"use client"

import type { CSSProperties } from "react"

import { ChevronDown, ListFilter } from "lucide-react"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Checkbox } from "@/components/ui/checkbox"
import {
  Drawer,
  DrawerContent,
  DrawerDescription,
  DrawerFooter,
  DrawerHeader,
  DrawerTitle,
  DrawerTrigger,
} from "@/components/ui/drawer"
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover"
import { TRANSACTION_STATUSES } from "@/features/settings/components/billing/transactions/constants"
import { useTransactionFilterMenu } from "@/features/settings/hooks/billing/transactions/use-transaction-filter-menu"
import { getTransactionStatusMeta } from "@/features/settings/utils/billing/transactions/transaction-status"
import { useIsMobile } from "@/hooks/use-mobile"

import { TransactionDateRangePicker } from "./transaction-date-range-picker"
import type {
  TransactionFilterMenuProps,
  TransactionStatusRowProps,
} from "./interfaces"

function StatusRow({ id, label, checked, onCheckedChange }: TransactionStatusRowProps) {
  return (
    <div className="flex items-center gap-2.5 px-1 py-1.5">
      <Checkbox id={id} checked={checked} onCheckedChange={onCheckedChange} />
      <label htmlFor={id} className="cursor-pointer text-sm">
        {label}
      </label>
    </div>
  )
}

export function TransactionFilterMenu({
  statuses,
  onStatusesChange,
  billedFrom,
  onBilledFromChange,
  billedTo,
  onBilledToChange,
  disabled,
}: TransactionFilterMenuProps) {
  const { open, onOpenChange, minDate } = useTransactionFilterMenu()
  const isMobile = useIsMobile()
  const allSelected = statuses.length === TRANSACTION_STATUSES.length
  const activeCount =
    (!allSelected ? 1 : 0) + (billedFrom ? 1 : 0) + (billedTo ? 1 : 0)

  function toggleStatus(status: string) {
    onStatusesChange(
      statuses.includes(status)
        ? statuses.filter((selected) => selected !== status)
        : [...statuses, status],
    )
  }

  function toggleAll() {
    onStatusesChange(allSelected ? [] : [...TRANSACTION_STATUSES])
  }

  function clearAll() {
    onStatusesChange([...TRANSACTION_STATUSES])
    onBilledFromChange("")
    onBilledToChange("")
  }

  const triggerButton = (
    <Button
      type="button"
      variant="outline"
      disabled={disabled}
      className="w-full justify-between lg:w-auto"
    >
      <span className="flex items-center gap-1.5">
        <ListFilter aria-hidden="true" />
        Filters
        {activeCount > 0 ? <Badge variant="brandSoft">{activeCount}</Badge> : null}
      </span>
      <ChevronDown aria-hidden="true" />
    </Button>
  )

  const filterBody = (
    <>
      <div className="space-y-1">
        <p className="text-sm font-medium">Status</p>
        <StatusRow
          id="transaction-status-all"
          label="All"
          checked={allSelected}
          onCheckedChange={toggleAll}
        />
        {TRANSACTION_STATUSES.map((status) => (
          <StatusRow
            key={status}
            id={`transaction-status-${status}`}
            label={getTransactionStatusMeta(status).label}
            checked={statuses.includes(status)}
            onCheckedChange={() => toggleStatus(status)}
          />
        ))}
      </div>
      <div className="space-y-2">
        <p className="text-sm font-medium">Billed between</p>
        <TransactionDateRangePicker
          billedFrom={billedFrom}
          billedTo={billedTo}
          minDate={minDate}
          disabled={disabled}
          onChange={(from, to) => {
            onBilledFromChange(from)
            onBilledToChange(to)
          }}
        />
      </div>
    </>
  )

  const footerButtons = (
    <>
      <Button
        type="button"
        variant="ghost"
        size="sm"
        onClick={clearAll}
        disabled={activeCount === 0}
      >
        Clear all
      </Button>
      <Button type="button" variant="outline" size="sm" onClick={() => onOpenChange(false)}>
        Done
      </Button>
    </>
  )

  if (isMobile) {
    return (
      <Drawer open={open} showSwipeHandle onOpenChange={onOpenChange}>
        <DrawerTrigger render={triggerButton} />

        <DrawerContent style={{ "--drawer-inset": "12px" } as CSSProperties}>
          <DrawerHeader>
            <DrawerTitle>Filters</DrawerTitle>
            <DrawerDescription>Filter by status and billed date range.</DrawerDescription>
          </DrawerHeader>

          <div className="min-h-0 flex-1 space-y-4 overflow-y-auto px-6 pt-4">
            {filterBody}
          </div>

          <DrawerFooter>{footerButtons}</DrawerFooter>
        </DrawerContent>
      </Drawer>
    )
  }

  return (
    <Popover open={open} onOpenChange={onOpenChange}>
      <PopoverTrigger asChild>{triggerButton}</PopoverTrigger>
      <PopoverContent align="end" className="w-72">
        <div className="space-y-4">
          {filterBody}
          <div className="flex items-center justify-between border-t pt-3">
            {footerButtons}
          </div>
        </div>
      </PopoverContent>
    </Popover>
  )
}
