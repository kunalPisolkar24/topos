import type { SubscriptionSuccessText } from "@/features/settings/hooks/billing/subscription/interfaces"
import type { SubscriptionManagementInput } from "@/features/settings/schemas/types"
import { AuthedFetchError } from "@/features/settings/services/query-fetcher"

export const SUBSCRIPTION_MANAGEMENT_TEXT = {
  success: {
    cancelScheduled: {
      title: "Cancellation scheduled",
      description: "Premium access continues until the end of the current period.",
    },
    cancelImmediate: {
      title: "Subscription canceled",
      description: "Premium access has ended.",
    },
    pauseScheduled: {
      title: "Pause scheduled",
      description: "Your subscription will pause at the end of the current period.",
    },
    pauseImmediate: {
      title: "Subscription paused",
      description: "Premium access is paused.",
    },
    resumeImmediate: {
      title: "Subscription resumed",
      description: "Your subscription is active again.",
    },
    resumeScheduled: {
      title: "Resume scheduled",
      description: "Your subscription will resume on the date you picked.",
    },
    removed: {
      title: "Scheduled change undone",
      description: "Your subscription will continue without the scheduled change.",
    },
  },
  lockedDescription:
    "This subscription already has a scheduled change. Undo it before making another change.",
  invalidDescription: "Please check the dates and try again.",
  invalidGenericDescription: "That change isn't valid for this subscription. Please try again.",
  failedDescription: "Unable to update your subscription. Please try again.",
} as const


export function subscriptionSuccessText(
  input: SubscriptionManagementInput,
): SubscriptionSuccessText {
  const success = SUBSCRIPTION_MANAGEMENT_TEXT.success

  switch (input.action) {
    case "cancel":
      return input.effectiveFrom === "immediately" ? success.cancelImmediate : success.cancelScheduled
    case "pause":
      return input.effectiveFrom === "immediately" ? success.pauseImmediate : success.pauseScheduled
    case "resume":
      return input.immediately ? success.resumeImmediate : success.resumeScheduled
    case "removeScheduledChange":
      return success.removed
  }
}

export function subscriptionManagementErrorMessage(
  error: unknown,
  variables: SubscriptionManagementInput | undefined,
): string | null {
  if (!error) return null

  const inputHasDate = (() => {
    if (!variables) return false
    if (variables.action === "pause") return Boolean(variables.resumeAt)
    if (variables.action === "resume") return Boolean(variables.at)
    return false
  })()

  if (error instanceof AuthedFetchError && error.code === "failed_precondition") {
    return SUBSCRIPTION_MANAGEMENT_TEXT.lockedDescription
  }
  if (error instanceof AuthedFetchError && error.code === "invalid_argument") {
    return inputHasDate
      ? SUBSCRIPTION_MANAGEMENT_TEXT.invalidDescription
      : SUBSCRIPTION_MANAGEMENT_TEXT.invalidGenericDescription
  }
  return SUBSCRIPTION_MANAGEMENT_TEXT.failedDescription
}
