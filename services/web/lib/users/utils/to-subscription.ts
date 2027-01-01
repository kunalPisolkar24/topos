import type { Subscription, SubscriptionResponse } from "../types"
import { toBillingAddress } from "./to-billing-address"

function orNull(value: string | undefined): string | null {
  return value ? value : null
}

export function toSubscription(response: SubscriptionResponse): Subscription {
  return {
    id: response.id ?? "",
    status: response.status ?? "",
    priceId: response.priceId ?? "",
    customerId: response.customerId ?? "",
    environment: response.environment ?? "",
    currencyCode: response.currencyCode ?? "",
    currentPeriodStart: orNull(response.currentPeriodStart),
    currentPeriodEnd: orNull(response.currentPeriodEnd),
    nextBilledAt: orNull(response.nextBilledAt),
    scheduledAction: orNull(response.scheduledAction),
    scheduledEffectiveAt: orNull(response.scheduledEffectiveAt),
    scheduledResumeAt: orNull(response.scheduledResumeAt),
    cancelRequestedAt: orNull(response.cancelRequestedAt),
    canceledAt: orNull(response.canceledAt),
    pausedAt: orNull(response.pausedAt),
    startedAt: orNull(response.startedAt),
    address: response.address ? toBillingAddress(response.address) : null,
  }
}
