"use client"

import { createColumnHelper } from "@tanstack/react-table"

import { Badge } from "@/components/ui/badge"
import { formatShortDate } from "@/features/settings/utils/format-date"
import { formatMoney } from "@/features/settings/utils/billing/transactions/format-money"
import { getTransactionStatusMeta } from "@/features/settings/utils/billing/transactions/transaction-status"
import type { PaymentTransaction } from "@/lib/users/types"

import type { DataTableFeatures } from "./data-table-features"
import { InvoiceDownloadButton } from "./invoice-download-button"
import type { TransactionColumnsOptions } from "./interfaces"

const columnHelper = createColumnHelper<DataTableFeatures, PaymentTransaction>()

export function transactionColumns({ onDownload, downloadingId }: TransactionColumnsOptions) {
  return columnHelper.columns([
    columnHelper.accessor("billedAt", {
      header: "Date",
      cell: ({ row }) => {
        const billedAt = formatShortDate(row.original.billedAt)
        return <span className="whitespace-nowrap">{billedAt ?? "—"}</span>
      },
    }),
    columnHelper.accessor("invoiceNumber", {
      header: "Invoice #",
      cell: ({ row }) => {
        const invoiceNumber = row.original.invoiceNumber
        return invoiceNumber ? (
          <span className="block max-w-36 truncate tabular-nums" title={invoiceNumber}>
            {invoiceNumber}
          </span>
        ) : (
          <span className="text-muted-foreground">—</span>
        )
      },
    }),
    columnHelper.accessor("status", {
      header: "Status",
      cell: ({ row }) => {
        const meta = getTransactionStatusMeta(row.original.status)
        return <Badge variant={meta.variant}>{meta.label}</Badge>
      },
    }),
    columnHelper.accessor("totalMinor", {
      header: () => <div className="text-right">Amount</div>,
      cell: ({ row }) => (
        <div className="text-right font-medium whitespace-nowrap tabular-nums">
          {formatMoney(row.original.totalMinor, row.original.currencyCode)}
        </div>
      ),
    }),
    columnHelper.display({
      id: "invoice",
      header: () => <span className="sr-only">Invoice</span>,
      cell: ({ row }) => {
        const transaction = row.original
        return (
          <div className="flex justify-end">
            {transaction.invoiceAvailable ? (
              <InvoiceDownloadButton
                transaction={transaction}
                onDownload={onDownload}
                isDownloading={downloadingId === transaction.id}
              />
            ) : (
              <span className="text-muted-foreground">—</span>
            )}
          </div>
        )
      },
    }),
  ])
}
