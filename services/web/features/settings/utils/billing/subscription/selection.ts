import type { SubscriptionActionOption } from "@/features/settings/hooks/billing/subscription/interfaces"
import type {
  PauseResumeChoice,
  ResumeWhen,
} from "@/features/settings/hooks/billing/subscription/types"
import { toDateKey } from "@/features/settings/utils/date-key"
import type { Subscription } from "@/lib/users/types"

export function canSubmitSubscriptionAction(
  option: SubscriptionActionOption | null,
  pauseResume: PauseResumeChoice,
  resumeWhen: ResumeWhen,
  resumeDateKey: string | null,
): boolean {
  if (!option) return false

  if (option.kind === "pause") return pauseResume === "manual" || Boolean(resumeDateKey)
  if (option.kind === "resume") {
    return resumeWhen === "date" ? Boolean(resumeDateKey) : true
  }

  return true
}

export function initialResumeDateKey(
  option: SubscriptionActionOption,
  subscription: Subscription | null,
): string | null {
  if (!subscription) return null

  if (option.kind === "resume" && option.resumeMode === "date-only" && subscription.scheduledResumeAt) {
    return toDateKey(new Date(subscription.scheduledResumeAt))
  }

  if (option.kind === "resume" && option.resumeMode === "now-or-date" && subscription.scheduledAction === "resume" && subscription.scheduledEffectiveAt) {
    return toDateKey(new Date(subscription.scheduledEffectiveAt))
  }

  return null
}
