"use client"

import { useRef } from "react"
import { useInView } from "framer-motion"

import type { UseBillingSectionReturn } from "@/features/settings/hooks/billing/interfaces"
import { usePlanCard } from "@/features/settings/hooks/billing/subscription/use-plan-card"
import { useUsage } from "@/features/settings/hooks/use-usage"

export function useBillingSection(): UseBillingSectionReturn {
  const { usage, isPending, error, refetch, isRefetching } = useUsage()
  const planCard = usePlanCard({ hasPremiumUsage: usage?.premium ?? false })
  const transactionsRef = useRef<HTMLDivElement>(null)
  const hasSeenTransactions = useInView(transactionsRef, { once: true, margin: "200px" })

  return {
    usage,
    isPending,
    error,
    refetch,
    isRefetching,
    planCard,
    transactionsRef,
    hasSeenTransactions,
  }
}
