import Link from "next/link";

import { Button } from "@/components/ui/button";

import type { PricingCardCtaProps } from "./interfaces";

export function PricingCardCta({ plan, billingCycle, isCurrentPlan, ctaLabel, isCtaDisabled, onSelect }: PricingCardCtaProps) {
  if (isCurrentPlan) {
    return (
      <Button type="button" variant="secondary" size="model" className="w-full" disabled>
        Current plan
      </Button>
    );
  }

  if (onSelect || ctaLabel || isCtaDisabled) {
    return (
      <Button
        type="button"
        variant={plan.featured ? "brand" : "outline"}
        size="model"
        className="w-full"
        disabled={isCtaDisabled}
        onClick={() => onSelect?.(plan.id, billingCycle)}
      >
        {ctaLabel ?? plan.cta}
      </Button>
    );
  }

  return (
    <Button
      asChild
      variant={plan.featured ? "brand" : "outline"}
      size="model"
      className="w-full"
    >
      <Link href="/signup">{plan.cta}</Link>
    </Button>
  );
}
