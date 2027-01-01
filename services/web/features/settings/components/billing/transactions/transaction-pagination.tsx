"use client"

import { ChevronLeft, ChevronRight, ChevronsLeft, ChevronsRight } from "lucide-react"

import { Button } from "@/components/ui/button"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"

import { TRANSACTION_PAGE_SIZE_OPTIONS } from "./constants"
import type { TransactionPaginationProps } from "./interfaces"

export function TransactionPagination({
  pageIndex,
  pageCount,
  pageSize,
  rangeStart,
  rangeEnd,
  totalCount,
  onPageIndexChange,
  onPageSizeChange,
}: TransactionPaginationProps) {
  const canPreviousPage = pageIndex > 0
  const canNextPage = pageIndex < pageCount - 1

  return (
    <div className="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
      <p className="text-center text-xs text-muted-foreground tabular-nums lg:text-left">
        Showing {rangeStart} to {rangeEnd} of {totalCount}
      </p>
      <div className="flex items-center justify-between gap-4 lg:justify-end">
        <div className="flex items-center gap-2">
          <span className="hidden text-xs text-muted-foreground lg:inline">Rows per page</span>
          <Select
            value={String(pageSize)}
            onValueChange={(value) => onPageSizeChange(Number(value))}
          >
            <SelectTrigger className="h-8 w-17.5" size="sm" aria-label="Rows per page">
              <SelectValue />
            </SelectTrigger>
            <SelectContent side="top">
              {TRANSACTION_PAGE_SIZE_OPTIONS.map((option) => (
                <SelectItem key={option} value={String(option)}>
                  {option}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
        <div className="flex items-center gap-2">
          <span className="text-xs font-medium whitespace-nowrap tabular-nums">
            Page {pageIndex + 1} of {pageCount}
          </span>
          <div className="flex items-center gap-1">
            <Button
              type="button"
              variant="outline"
              size="icon"
              className="hidden size-8 lg:inline-flex"
              onClick={() => onPageIndexChange(0)}
              disabled={!canPreviousPage}
            >
              <span className="sr-only">Go to first page</span>
              <ChevronsLeft aria-hidden="true" />
            </Button>
            <Button
              type="button"
              variant="outline"
              size="icon"
              className="size-8"
              onClick={() => onPageIndexChange(Math.max(0, pageIndex - 1))}
              disabled={!canPreviousPage}
            >
              <span className="sr-only">Go to previous page</span>
              <ChevronLeft aria-hidden="true" />
            </Button>
            <Button
              type="button"
              variant="outline"
              size="icon"
              className="size-8"
              onClick={() => onPageIndexChange(Math.min(pageCount - 1, pageIndex + 1))}
              disabled={!canNextPage}
            >
              <span className="sr-only">Go to next page</span>
              <ChevronRight aria-hidden="true" />
            </Button>
            <Button
              type="button"
              variant="outline"
              size="icon"
              className="hidden size-8 lg:inline-flex"
              onClick={() => onPageIndexChange(pageCount - 1)}
              disabled={!canNextPage}
            >
              <span className="sr-only">Go to last page</span>
              <ChevronsRight aria-hidden="true" />
            </Button>
          </div>
        </div>
      </div>
    </div>
  )
}
