import type { TransactionStatusBadgeVariant } from "@/features/settings/components/billing/transactions/types"

export interface TransactionStatusMeta {
  label: string
  variant: TransactionStatusBadgeVariant
}

const TRANSACTION_STATUS_META: Record<string, TransactionStatusMeta> = {
  billed: { label: "Billed", variant: "brandSoft" },
  paid: { label: "Paid", variant: "success" },
  pending: { label: "Pending", variant: "secondary" },
  completed: { label: "Completed", variant: "success" },
  past_due: { label: "Past due", variant: "destructive" },
  canceled: { label: "Canceled", variant: "outline" },
  voided: { label: "Voided", variant: "outline" },
  draft: { label: "Draft", variant: "secondary" },
  ready: { label: "Ready", variant: "secondary" },
}

export function getTransactionStatusMeta(status: string): TransactionStatusMeta {
  const meta = TRANSACTION_STATUS_META[status.toLowerCase()]
  if (meta) return meta
  const label =
    status
      .split("_")
      .filter(Boolean)
      .map((word) => word.charAt(0).toUpperCase() + word.slice(1))
      .join(" ") || "Unknown"
  return { label, variant: "outline" }
}
