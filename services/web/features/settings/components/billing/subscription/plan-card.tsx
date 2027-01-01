import dynamic from "next/dynamic"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Skeleton } from "@/components/ui/skeleton"
import type { PlanCardProps } from "@/features/settings/components/billing/subscription/interfaces"
import { UsageStats } from "@/features/settings/components/billing/subscription/usage-stats"

const ManageSubscriptionDialog = dynamic(
  () =>
    import("@/features/settings/components/billing/subscription/manage-subscription-dialog").then(
      (mod) => mod.ManageSubscriptionDialog,
    ),
  { ssr: false },
)

export function PlanCardSkeleton() {
  return (
    <div className="rounded-xl border bg-card p-6">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div className="min-w-0 flex-1 space-y-2">
          <Skeleton className="h-7 w-36 max-w-full" />
          <Skeleton className="h-4 w-72 max-w-full" />
        </div>
        <Skeleton className="h-5 w-16" />
      </div>
      <div className="mt-6 border-t pt-6">
        <div className="space-y-5">
          <div className="space-y-2">
            <div className="flex items-baseline justify-between gap-3">
              <Skeleton className="h-4 w-24" />
              <Skeleton className="h-4 w-20" />
            </div>
            <Skeleton className="h-2 w-full" />
            <Skeleton className="h-3 w-32" />
          </div>
          <div className="rounded-lg bg-secondary/50 p-4">
            <Skeleton className="h-3 w-24" />
            <Skeleton className="mt-1 h-8 w-28" />
          </div>
        </div>
      </div>
      <div className="mt-6">
        <Skeleton className="h-9 w-36" />
      </div>
    </div>
  )
}

export function PlanCard({
  usage,
  display,
  onUpgrade,
  onManageSubscription,
  manageDialog,
}: PlanCardProps) {
  return (
    <div
      className={
        display.isPremium
          ? "rounded-xl border border-purple-500/20 bg-purple-500/[0.01] p-6"
          : "rounded-xl border bg-card p-6"
      }
    >
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div className="min-w-0 flex-1 space-y-1">
          <h3 className="text-xl font-semibold">{display.heading}</h3>
          <p className="text-sm text-muted-foreground">
            {display.isPremium
              ? "Advanced AI detection models with unlimited scans."
              : "Standard AI detection within daily usage limits."}
          </p>
        </div>
        <Badge variant={display.badgeVariant}>{display.badgeLabel}</Badge>
      </div>

      <div className="mt-6 border-t pt-6">
        <UsageStats usage={usage} />
      </div>

      <div className="mt-6 space-y-2">
        {display.detail ? (
          <p className="text-xs text-muted-foreground">{display.detail}</p>
        ) : null}
        {display.showUpgrade ? (
          <Button type="button" variant="brand" size="cta-sm" onClick={onUpgrade}>
            Upgrade now
          </Button>
        ) : display.canManage ? (
          <Button type="button" variant="outline" onClick={onManageSubscription}>
            Manage subscription
          </Button>
        ) : null}
      </div>

      {manageDialog.open ? <ManageSubscriptionDialog dialog={manageDialog} /> : null}
    </div>
  )
}
