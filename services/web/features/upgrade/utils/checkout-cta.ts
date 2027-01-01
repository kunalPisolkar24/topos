import type { PricingPlan } from "@/features/landing/interfaces"
import type { CheckoutCtaState } from "@/features/upgrade/interfaces"
import type { CheckoutStatus } from "@/features/upgrade/types"

const CTA_LABELS: Record<Exclude<CheckoutStatus, "ready">, string> = {
  unconfigured: "Coming soon",
  initializing: "Loading checkout…",
  activating: "Activating Flare…",
}

export function checkoutCtaState(plan: PricingPlan, status: CheckoutStatus): CheckoutCtaState {
  switch (status) {
    case "unconfigured":
      return { label: CTA_LABELS.unconfigured, disabled: true }
    case "initializing":
      return { label: CTA_LABELS.initializing, disabled: true }
    case "activating":
      return { label: CTA_LABELS.activating, disabled: true }
    case "ready":
      return { label: plan.cta, disabled: false }
  }
}
