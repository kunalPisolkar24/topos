import { Badge } from "@/components/ui/badge";
import { GlassPanel } from "@/components/ui/glass-panel";

import { FeatureList } from "./feature-list";
import type { PricingCardProps } from "./interfaces";
import { PricingCardCta } from "./pricing-card-cta";
import { PricingCardPrice } from "./pricing-card-price";

export function PricingCard({ plan, billingCycle, isCurrentPlan, ctaLabel, isCtaDisabled, onSelect }: PricingCardProps) {
  return (
    <GlassPanel elevated={plan.featured} brand={plan.featured} className="flex h-full flex-col overflow-hidden">
      <div className="flex flex-1 flex-col p-6">
        <div className="flex items-start justify-between gap-3">
          <h3 className="text-xl font-semibold sm:text-2xl">{plan.name}</h3>
          {isCurrentPlan ? (
            <Badge variant="brand">Current plan</Badge>
          ) : plan.featured ? (
            <Badge variant="secondary">Most Popular</Badge>
          ) : null}
        </div>

        <p className="mt-2 text-sm text-muted-foreground">{plan.description}</p>

        <PricingCardPrice plan={plan} billingCycle={billingCycle} />

        <div className="mt-6 h-px w-full bg-black/10 dark:bg-white/10" />
        <h4 className="mt-6 text-xs font-semibold uppercase tracking-wide text-foreground">
          What&apos;s Included
        </h4>
        <FeatureList features={plan.features} className="mt-4" />
      </div>

      <div className="p-6 pt-0">
        <PricingCardCta
          plan={plan}
          billingCycle={billingCycle}
          isCurrentPlan={isCurrentPlan}
          ctaLabel={ctaLabel}
          isCtaDisabled={isCtaDisabled}
          onSelect={onSelect}
        />
      </div>

      {plan.featured && (
        <div className="h-1 w-full bg-gradient-to-r from-blue-500 to-purple-500" />
      )}
    </GlassPanel>
  );
}
