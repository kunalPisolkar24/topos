export type ManageSubscriptionStep = "choose" | "configure"

export type SubscriptionTiming = "immediately" | "next_billing_period"

export type PauseResumeChoice = "manual" | "date"

export type ResumeWhen = "now" | "date"

export type SubscriptionBadgeVariant = "brand" | "secondary" | "outline"

export type SubscriptionDisplayKind =
  | "free"
  | "active"
  | "trialing"
  | "past_due"
  | "scheduled_cancel"
  | "scheduled_pause"
  | "paused"
  | "scheduled_resume"
  | "canceled"

export type SubscriptionActionKind = "pause" | "resume" | "cancel" | "removeScheduledChange"
