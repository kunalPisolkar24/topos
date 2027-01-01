"use client"

import dynamic from "next/dynamic"

import { ErrorPill } from "@/components/ui/error-pill"
import { Skeleton } from "@/components/ui/skeleton"
import {
  PaymentAddressCard,
  PaymentAddressCardSkeleton,
} from "@/features/settings/components/billing/payment-address/payment-address-card"
import {
  PaymentMethodCard,
  PaymentMethodCardSkeleton,
} from "@/features/settings/components/billing/payment-method/payment-method-card"
import { PlanCard, PlanCardSkeleton } from "@/features/settings/components/billing/subscription/plan-card"
import { SettingsSection } from "@/features/settings/components/layout/settings-section"
import { useBillingSection } from "@/features/settings/hooks/billing/use-billing-section"

function TransactionHistoryPlaceholder() {
  return (
    <div aria-hidden="true" className="min-h-64 rounded-xl border bg-card p-4 lg:p-6">
      <div className="space-y-4">
        <div className="space-y-2">
          <Skeleton className="h-5 w-44 max-w-full" />
          <Skeleton className="h-4 w-60 max-w-full" />
        </div>
        <Skeleton className="h-9 w-full" />
        <Skeleton className="h-9 w-full lg:w-44" />
        <div className="space-y-3 rounded-md border p-4">
          {[1, 2, 3].map((row) => (
            <div key={row} className="flex items-center gap-4">
              <Skeleton className="h-4 flex-1" />
              <Skeleton className="h-4 flex-1" />
              <Skeleton className="h-4 flex-1" />
              <Skeleton className="size-8 shrink-0" />
            </div>
          ))}
        </div>
      </div>
    </div>
  )
}

const TransactionHistory = dynamic(
  () =>
    import("@/features/settings/components/billing/transactions/transaction-history").then(
      (mod) => mod.TransactionHistory,
    ),
  { loading: () => <TransactionHistoryPlaceholder /> },
)

export function BillingSection() {
  const {
    usage,
    isPending,
    error,
    refetch,
    isRefetching,
    onUpgrade,
    planCard,
    transactionsRef,
    hasSeenTransactions,
  } = useBillingSection()

  return (
    <SettingsSection title="Billing" description="Your current plan and usage.">
      <div className="space-y-6">
        {isPending ? (
          <>
            <p role="status" className="sr-only">
              Loading billing...
            </p>
            <div aria-hidden="true">
              <PlanCardSkeleton />
            </div>
            <div aria-hidden="true">
              <PaymentMethodCardSkeleton />
            </div>
            <div aria-hidden="true">
              <PaymentAddressCardSkeleton />
            </div>
          </>
        ) : error || !usage ? (
          <ErrorPill onRetry={refetch} isRetrying={isRefetching}>
            Unable to load billing details.
          </ErrorPill>
        ) : (
          <>
            <PlanCard
              usage={usage}
              subscription={planCard.subscription}
              display={planCard.display}
              onUpgrade={onUpgrade}
              onManageSubscription={planCard.onManageSubscription}
              manageDialog={planCard.manageDialog}
            />
            <PaymentMethodCard />
            <PaymentAddressCard />
          </>
        )}
        {hasSeenTransactions ? (
          <TransactionHistory />
        ) : (
          <div ref={transactionsRef}>
            <TransactionHistoryPlaceholder />
          </div>
        )}
      </div>
    </SettingsSection>
  )
}
