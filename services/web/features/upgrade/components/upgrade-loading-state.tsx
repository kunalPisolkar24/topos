import { Container } from "@/components/layout/container"
import { GlassPanel } from "@/components/ui/glass-panel"
import { Skeleton } from "@/components/ui/skeleton"
import { UpgradeShell } from "@/features/upgrade/components/upgrade-shell"
import { UPGRADE_TEXT } from "@/features/upgrade/constants"
import { PRICING_PLANS } from "@/features/landing/constants"

function PlanCardSkeleton({
  featured,
  featureCount,
}: {
  featured: boolean
  featureCount: number
}) {
  return (
    <GlassPanel className="flex h-full flex-col overflow-hidden">
      <div className="flex flex-1 flex-col p-6">
        <div className="flex items-start justify-between gap-3">
          <Skeleton className="h-6 w-24 sm:h-7" />
          <Skeleton className="h-5 w-24" />
        </div>
        <div className="mt-2 space-y-2">
          <Skeleton className="h-4 w-full" />
          <Skeleton className="h-4 w-3/4 sm:hidden" />
        </div>
        <div className="mt-8 flex items-baseline gap-1">
          <Skeleton className="h-8 w-28 sm:h-9" />
          <Skeleton className="h-4 w-10" />
        </div>
        <div className="mt-6 h-px w-full bg-black/10 dark:bg-white/10" />
        <Skeleton className="mt-6 h-3 w-28" />
        <div className="mt-4 space-y-3">
          {Array.from({ length: featureCount }, (_, index) => (
            <div key={index} className="flex items-start gap-3">
              <Skeleton className="mt-0.5 size-5 shrink-0" />
              <Skeleton className="h-4 w-full" />
            </div>
          ))}
        </div>
      </div>
      <div className="p-6 pt-0">
        <Skeleton className="h-11 w-full" />
      </div>
      {featured ? (
        <div className="h-1 w-full bg-gradient-to-r from-blue-500 to-purple-500" />
      ) : null}
    </GlassPanel>
  )
}

export function UpgradeLoadingState() {
  return (
    <UpgradeShell>
      <p role="status" className="sr-only">
        {UPGRADE_TEXT.loading}
      </p>
      <div aria-hidden="true">
        <Skeleton className="h-9 w-20" />
        <Container className="mt-10 flex flex-col items-center">
          <Skeleton className="h-9 w-60 max-w-full" />
          <div className="mt-10 grid w-full grid-cols-1 gap-8 lg:grid-cols-2 lg:gap-12">
            {PRICING_PLANS.map((plan) => (
              <div key={plan.id} className="h-full">
                <PlanCardSkeleton featured={plan.featured ?? false} featureCount={plan.features.length} />
              </div>
            ))}
          </div>
          <div className="mt-8 flex w-full justify-center">
            <Skeleton className="h-4 w-72 max-w-full" />
          </div>
        </Container>
      </div>
    </UpgradeShell>
  )
}
