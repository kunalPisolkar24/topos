"use client"

import { useState } from "react"
import { cn } from "cn"
import { Calendar as CalendarIcon } from "lucide-react"

import { Button } from "@/components/ui/button"
import { Calendar } from "@/components/ui/calendar"
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover"
import { formatDateKeyLabel, fromDateKey, toDateKey } from "@/features/settings/utils/date-key"

import type { ResumeDateFieldProps } from "./interfaces"

export function ResumeDateField({ value, onChange, disabled }: ResumeDateFieldProps) {
  const [open, setOpen] = useState(false)
  const today = new Date()
  const startOfToday = new Date(today.getFullYear(), today.getMonth(), today.getDate())
  const selectedDate = value ? fromDateKey(value) : undefined
  const endMonth = new Date(today.getFullYear(), today.getMonth(), 1)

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
          <span className={cn("truncate", !selectedDate && "text-muted-foreground")}>
            {selectedDate ? formatDateKeyLabel(selectedDate) : "Pick a date"}
          </span>
        </Button>
      </PopoverTrigger>
      <PopoverContent align="start" className="w-auto">
        <Calendar
          mode="single"
          selected={selectedDate}
          onSelect={(date) => {
            onChange(date ? toDateKey(date) : null)
            if (date) setOpen(false)
          }}
          captionLayout="dropdown"
          reverseYears
          startMonth={startOfToday}
          endMonth={endMonth}
          defaultMonth={selectedDate ?? startOfToday}
          disabled={{ before: startOfToday }}
        />
      </PopoverContent>
    </Popover>
  )
}
