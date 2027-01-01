"use client"

import { PricingPlans } from "@/features/landing/components/pricing"
import { ComingSoonNote } from "@/features/upgrade/components/coming-soon-note"
import { UpgradeErrorState } from "@/features/upgrade/components/upgrade-error-state"
import { UpgradeHeader } from "@/features/upgrade/components/upgrade-header"
import { UpgradeLoadingState } from "@/features/upgrade/components/upgrade-loading-state"
import { UpgradeShell } from "@/features/upgrade/components/upgrade-shell"
import { useUpgradeView } from "@/features/upgrade/hooks/use-upgrade-view"

const FREE_PLAN_ID = "spark"

export function UpgradeView() {
  const {
    usage,
    isPending,
    error,
    onRetry,
    onBack,
    openCheckout,
    ctaStateForPlan,
    showComingSoonNote,
  } = useUpgradeView()

  if (isPending) {
    return <UpgradeLoadingState />
  }

  if (error || !usage) {
    return <UpgradeErrorState onRetry={onRetry} />
  }

  if (usage.premium) return null

  return (
    <UpgradeShell>
      <UpgradeHeader onBack={onBack} />
      <PricingPlans
        stackedUntilLg
        currentPlanId={FREE_PLAN_ID}
        ctaLabelForPlan={(plan) => ctaStateForPlan(plan).label}
        isCtaDisabledForPlan={(plan) => ctaStateForPlan(plan).disabled}
        onPlanSelect={(planId, billingCycle) => {
          void openCheckout(planId, billingCycle)
        }}
      />
      {showComingSoonNote ? <ComingSoonNote /> : null}
    </UpgradeShell>
  )
}
