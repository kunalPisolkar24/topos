"use client"

import { Download } from "lucide-react"

import { Spinner } from "@/components/ui/spinner"

import type { InvoiceDownloadButtonProps } from "./interfaces"

export function InvoiceDownloadButton({
  transaction,
  onDownload,
  isDownloading,
}: InvoiceDownloadButtonProps) {
  return (
    <button
      type="button"
      disabled={isDownloading}
      onClick={() => onDownload(transaction)}
      aria-label={
        transaction.invoiceNumber
          ? `Download invoice ${transaction.invoiceNumber}`
          : "Download invoice"
      }
      className="inline-flex size-8 shrink-0 cursor-pointer items-center justify-center rounded-lg border border-purple-500/50 bg-purple-500/10 text-purple-600 transition-colors outline-none hover:bg-purple-500/20 focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 disabled:pointer-events-none disabled:opacity-50 dark:border-purple-400/50 dark:bg-purple-500/20 dark:text-purple-400"
    >
      {isDownloading ? (
        <Spinner />
      ) : (
        <Download className="size-4" aria-hidden="true" />
      )}
    </button>
  )
}
