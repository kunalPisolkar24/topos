import type { RefObject } from "react"

import type { UsePlanCardReturn } from "@/features/settings/hooks/billing/subscription/interfaces"
import type { Usage } from "@/lib/users/types"

export interface UseBillingSectionReturn {
  usage: Usage | null
  isPending: boolean
  error: Error | null
  refetch: () => void
  isRefetching: boolean
  onUpgrade: () => void
  planCard: UsePlanCardReturn
  transactionsRef: RefObject<HTMLDivElement | null>
  hasSeenTransactions: boolean
}
