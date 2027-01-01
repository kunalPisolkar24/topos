import type {
  SubscriptionActionOption,
  SubscriptionDisplay,
} from "@/features/settings/hooks/billing/subscription/interfaces"
import type { Subscription } from "@/lib/users/types"
import { formatShortDate } from "@/features/settings/utils/format-date"

const ACTIVE_STATUSES = new Set(["active", "trialing", "past_due"])

function scheduledDate(subscription: Subscription): string | null {
  return formatShortDate(subscription.scheduledEffectiveAt ?? subscription.currentPeriodEnd)
}

export function getSubscriptionDisplay(
  subscription: Subscription | null,
  hasPremiumUsage: boolean,
): SubscriptionDisplay {
  if (!subscription) {
    return hasPremiumUsage
      ? {
          kind: "active",
          heading: "Premium plan",
          badgeLabel: "Premium",
          badgeVariant: "brand",
          detail: null,
          isPremium: true,
          canManage: false,
          showUpgrade: false,
        }
      : {
          kind: "free",
          heading: "Free plan",
          badgeLabel: "Free",
          badgeVariant: "secondary",
          detail: null,
          isPremium: false,
          canManage: false,
          showUpgrade: true,
        }
  }

  if (subscription.status === "canceled") {
    const canceledOn = formatShortDate(subscription.canceledAt)
    return {
      kind: "canceled",
      heading: "Free plan",
      badgeLabel: "Canceled",
      badgeVariant: "outline",
      detail: canceledOn
        ? `Your subscription was canceled on ${canceledOn}.`
        : "Your subscription has been canceled.",
      isPremium: false,
      canManage: false,
      showUpgrade: true,
    }
  }

  if (subscription.status === "paused") {
    const isScheduledResume = subscription.scheduledAction === "resume"
    const resumesOn = formatShortDate(subscription.scheduledEffectiveAt)
    return {
      kind: isScheduledResume ? "scheduled_resume" : "paused",
      heading: "Premium plan",
      badgeLabel: "Paused",
      badgeVariant: "outline",
      detail:
        isScheduledResume && resumesOn
          ? `Resumes on ${resumesOn}.`
          : "Premium access is paused until you resume.",
      isPremium: true,
      canManage: true,
      showUpgrade: false,
    }
  }

  if (subscription.scheduledAction === "cancel" && ACTIVE_STATUSES.has(subscription.status)) {
    const cancelsOn = scheduledDate(subscription)
    return {
      kind: "scheduled_cancel",
      heading: "Premium plan",
      badgeLabel: "Premium",
      badgeVariant: "brand",
      detail: cancelsOn
        ? `Cancels on ${cancelsOn} — premium continues until then.`
        : "Cancellation is scheduled — premium continues until then.",
      isPremium: true,
      canManage: true,
      showUpgrade: false,
    }
  }

  if (subscription.scheduledAction === "pause" && ACTIVE_STATUSES.has(subscription.status)) {
    const pausesOn = scheduledDate(subscription)
    const resumesOn = formatShortDate(subscription.scheduledResumeAt)
    return {
      kind: "scheduled_pause",
      heading: "Premium plan",
      badgeLabel: "Premium",
      badgeVariant: "brand",
      detail: pausesOn
        ? `Pauses on ${pausesOn}${resumesOn ? ` · Resumes on ${resumesOn}` : ""}.`
        : "A pause is scheduled.",
      isPremium: true,
      canManage: true,
      showUpgrade: false,
    }
  }

  if (subscription.status === "past_due") {
    return {
      kind: "past_due",
      heading: "Premium plan",
      badgeLabel: "Past due",
      badgeVariant: "outline",
      detail: "Your last payment did not go through. Update your payment method or manage your subscription.",
      isPremium: true,
      canManage: true,
      showUpgrade: false,
    }
  }

  if (subscription.status === "trialing") {
    return {
      kind: "trialing",
      heading: "Premium plan",
      badgeLabel: "Premium",
      badgeVariant: "brand",
      detail: null,
      isPremium: true,
      canManage: true,
      showUpgrade: false,
    }
  }

  return {
    kind: "active",
    heading: "Premium plan",
    badgeLabel: "Premium",
    badgeVariant: "brand",
    detail: null,
    isPremium: true,
    canManage: subscription.status === "active",
    showUpgrade: false,
  }
}

export function getSubscriptionActions(
  subscription: Subscription | null,
): SubscriptionActionOption[] {
  if (!subscription || subscription.status === "canceled") return []

  if (subscription.scheduledAction === "cancel" && ACTIVE_STATUSES.has(subscription.status)) {
    const cancelsOn = scheduledDate(subscription)
    return [
      {
        kind: "removeScheduledChange",
        title: "Undo scheduled cancellation",
        description: cancelsOn
          ? `Keep your subscription instead of canceling on ${cancelsOn}.`
          : "Keep your subscription instead of canceling.",
        resumeMode: null,
        cancelTiming: null,
      },
    ]
  }

  if (subscription.scheduledAction === "pause" && ACTIVE_STATUSES.has(subscription.status)) {
    const resumesOn = formatShortDate(subscription.scheduledResumeAt)
    return [
      {
        kind: "removeScheduledChange",
        title: "Undo scheduled pause",
        description: "Keep your subscription active without the scheduled pause.",
        resumeMode: null,
        cancelTiming: null,
      },
      {
        kind: "resume",
        title: "Change resume date",
        description: resumesOn
          ? `Currently set to resume on ${resumesOn}. Pick a new date.`
          : "Pick a new date for your subscription to resume after the pause.",
        resumeMode: "date-only",
        cancelTiming: null,
      },
    ]
  }

  if (subscription.scheduledAction === "resume" && subscription.status === "paused") {
    const resumesOn = formatShortDate(subscription.scheduledEffectiveAt)
    return [
      {
        kind: "removeScheduledChange",
        title: "Undo scheduled resume",
        description: "Stay paused until you resume manually.",
        resumeMode: null,
        cancelTiming: null,
      },
      {
        kind: "resume",
        title: "Resume subscription",
        description: resumesOn
          ? `Currently set to resume on ${resumesOn}. Resume now or pick a new date.`
          : "Resume now or pick a new date.",
        resumeMode: "now-or-date",
        cancelTiming: null,
      },
    ]
  }

  if (subscription.status === "paused") {
    return [
      {
        kind: "resume",
        title: "Resume subscription",
        description: "Resume now or pick a date to resume automatically.",
        resumeMode: "now-or-date",
        cancelTiming: null,
      },
      {
        kind: "cancel",
        title: "Cancel subscription",
        description: "Cancel right away. Premium access ends immediately.",
        resumeMode: null,
        cancelTiming: "immediate-only",
      },
    ]
  }

  if (ACTIVE_STATUSES.has(subscription.status)) {
    return [
      {
        kind: "pause",
        title: "Pause subscription",
        description: "Pause now or at the end of the current period, with an optional resume date.",
        resumeMode: null,
        cancelTiming: null,
      },
      {
        kind: "cancel",
        title: "Cancel subscription",
        description: "Cancel at the end of the current period, or immediately.",
        resumeMode: null,
        cancelTiming: "both",
      },
    ]
  }

  return []
}
