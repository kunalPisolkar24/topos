import type { Subscription } from "@/lib/users/types"

const ENTITLED_STATUSES = new Set(["active", "trialing"])
const BLOCKING_SCHEDULED_ACTIONS = new Set(["cancel", "pause"])

function parseTime(value: string | null): number | null {
  if (!value) return null
  const time = new Date(value).getTime()
  return Number.isNaN(time) ? null : time
}

// Mirrors the users service entitlement rule so the client can confirm
// activation by polling our own backend instead of trusting Paddle.
export function isEntitled(subscription: Subscription | null, now = new Date()): boolean {
  if (!subscription || !ENTITLED_STATUSES.has(subscription.status)) return false

  const nowMs = now.getTime()

  if (
    subscription.scheduledAction &&
    BLOCKING_SCHEDULED_ACTIONS.has(subscription.scheduledAction)
  ) {
    const effectiveAt = parseTime(subscription.scheduledEffectiveAt)
    if (effectiveAt !== null && effectiveAt <= nowMs) return false
  }

  const periodEnd = parseTime(subscription.currentPeriodEnd)
  return periodEnd !== null && periodEnd > nowMs
}
