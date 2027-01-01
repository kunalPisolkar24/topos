"use client"

import { useTable } from "@tanstack/react-table"

import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table"

import { dataTableFeatures } from "./data-table-features"
import type { TransactionsTableProps } from "./interfaces"

export function TransactionsTable({
  columns,
  data,
  pageIndex,
  pageSize,
  totalCount,
  onPaginationChange,
  emptyState,
}: TransactionsTableProps) {
  const pagination = { pageIndex, pageSize }
  const table = useTable({
    features: dataTableFeatures,
    data,
    columns,
    manualPagination: true,
    rowCount: totalCount,
    state: { pagination },
    onPaginationChange: (updater) => {
      onPaginationChange(typeof updater === "function" ? updater(pagination) : updater)
    },
  })

  const rows = table.getRowModel().rows

  return (
    <div className="scrollbar-none min-w-0 overflow-x-auto rounded-md border">
      <Table>
        <TableHeader>
          {table.getHeaderGroups().map((headerGroup) => (
            <TableRow key={headerGroup.id}>
              {headerGroup.headers.map((header) => (
                <TableHead
                  key={header.id}
                  className={header.column.id === "invoiceNumber" ? "hidden lg:table-cell" : undefined}
                >
                  {header.isPlaceholder ? null : <table.FlexRender header={header} />}
                </TableHead>
              ))}
            </TableRow>
          ))}
        </TableHeader>
        <TableBody>
          {rows.length > 0 ? (
            rows.map((row) => (
              <TableRow key={row.id}>
                {row.getVisibleCells().map((cell) => (
                  <TableCell
                    key={cell.id}
                    className={cell.column.id === "invoiceNumber" ? "hidden lg:table-cell" : undefined}
                  >
                    <table.FlexRender cell={cell} />
                  </TableCell>
                ))}
              </TableRow>
            ))
          ) : (
            <TableRow>
              <TableCell colSpan={columns.length} className="h-24 text-center">
                {emptyState}
              </TableCell>
            </TableRow>
          )}
        </TableBody>
      </Table>
    </div>
  )
}
