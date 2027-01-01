"use client"

import { useMutation, useQueryClient } from "@tanstack/react-query"
import { useCallback } from "react"

import { INVOICE_DOWNLOAD_ERROR } from "@/features/settings/hooks/billing/transactions/errors"
import type {
  TransactionInvoiceResponse,
  UseInvoiceDownloadReturn,
} from "@/features/settings/hooks/billing/transactions/interfaces"
import { fetchAuthedJson } from "@/features/settings/services/query-fetcher"
import type { PaymentTransaction } from "@/lib/users/types"

export function useInvoiceDownload(): UseInvoiceDownloadReturn {
  const queryClient = useQueryClient()

  const mutation = useMutation({
    retry: false,
    mutationFn: (transaction: PaymentTransaction): Promise<TransactionInvoiceResponse> =>
      fetchAuthedJson<TransactionInvoiceResponse>(
        `/api/transactions/${encodeURIComponent(transaction.id)}/invoice`,
        queryClient,
      ),
  })
  const { mutate } = mutation

  const download = useCallback(
    (transaction: PaymentTransaction) => {
      mutate(transaction, {
        onSuccess: (data) => {
          // Paddle serves the invoice with disposition=attachment, so a
          // same-tab anchor click downloads the file without navigating.
          const anchor = document.createElement("a")
          anchor.href = data.url
          anchor.download = `${transaction.invoiceNumber || transaction.id}.pdf`
          anchor.rel = "noopener noreferrer"
          document.body.appendChild(anchor)
          anchor.click()
          anchor.remove()
        },
      })
    },
    [mutate],
  )

  return {
    download,
    downloadingId: mutation.isPending ? (mutation.variables?.id ?? null) : null,
    downloadErrorMessage: mutation.error ? INVOICE_DOWNLOAD_ERROR : null,
  }
}
