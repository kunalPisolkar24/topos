"use client"

import { cn } from "cn"
import { Calendar as CalendarIcon } from "lucide-react"
import { useState } from "react"
import type { DateRange } from "react-day-picker"

import { Button } from "@/components/ui/button"
import { Calendar } from "@/components/ui/calendar"
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover"
import {
  formatDateKeyLabel,
  fromDateKey,
  toDateKey,
} from "@/features/settings/utils/date-key"

import type { TransactionDateRangePickerProps } from "./interfaces"

export function TransactionDateRangePicker({
  billedFrom,
  billedTo,
  onChange,
  minDate,
  disabled,
}: TransactionDateRangePickerProps) {
  const [open, setOpen] = useState(false)
  const today = new Date()
  const fromDate = billedFrom ? fromDateKey(billedFrom) : undefined
  const toDate = billedTo ? fromDateKey(billedTo) : undefined
  const selected: DateRange | undefined =
    fromDate || toDate ? { from: fromDate, to: toDate } : undefined

  const startMonth = minDate
    ? new Date(minDate.getFullYear(), minDate.getMonth(), 1)
    : new Date(today.getFullYear() - 5, 0, 1)
  const endMonth = new Date(today.getFullYear(), today.getMonth(), 1)

  const label = !fromDate
    ? "Pick dates"
    : toDate
      ? `${formatDateKeyLabel(fromDate)} – ${formatDateKeyLabel(toDate)}`
      : `${formatDateKeyLabel(fromDate)} – Pick end date`

  function handleSelect(range: DateRange | undefined) {
    onChange(range?.from ? toDateKey(range.from) : "", range?.to ? toDateKey(range.to) : "")
    if (range?.from && range?.to) setOpen(false)
  }

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger asChild>
        <Button
          type="button"
          variant="outline"
          disabled={disabled}
          className="w-full justify-start text-left"
        >
          <CalendarIcon aria-hidden="true" />
          <span className={cn("truncate", !billedFrom && "text-muted-foreground")}>{label}</span>
        </Button>
      </PopoverTrigger>
      <PopoverContent align="end" className="w-auto">
        <Calendar
          mode="range"
          selected={selected}
          onSelect={handleSelect}
          captionLayout="dropdown"
          reverseYears
          startMonth={startMonth}
          endMonth={endMonth}
          defaultMonth={fromDate ?? minDate ?? today}
          disabled={[...(minDate ? [{ before: minDate }] : []), { after: today }]}
        />
      </PopoverContent>
    </Popover>
  )
}
