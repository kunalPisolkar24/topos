import type { SubscriptionActionOption } from "@/features/settings/hooks/billing/subscription/interfaces"
import type { SubscriptionTiming } from "@/features/settings/hooks/billing/subscription/types"
import type { SubscriptionManagementInput } from "@/features/settings/schemas/types"
import { fromDateKey } from "@/features/settings/utils/date-key"

export function buildSubscriptionManagementInput(
  option: SubscriptionActionOption,
  timing: SubscriptionTiming,
  pauseResume: "manual" | "date",
  resumeWhen: "now" | "date",
  resumeDateKey: string | null,
): SubscriptionManagementInput | null {
  switch (option.kind) {
    case "cancel":
      return { action: "cancel", effectiveFrom: timing }
    case "pause": {
      if (pauseResume !== "date") return { action: "pause", effectiveFrom: timing }

      const resumeDate = resumeDateKey ? fromDateKey(resumeDateKey) : undefined
      if (!resumeDate) return null
      return { action: "pause", effectiveFrom: timing, resumeAt: resumeDate.toISOString() }
    }
    case "resume": {
      if (resumeWhen !== "date") return { action: "resume", immediately: true }

      const resumeDate = resumeDateKey ? fromDateKey(resumeDateKey) : undefined
      if (!resumeDate) return null
      return { action: "resume", immediately: false, at: resumeDate.toISOString() }
    }
    case "removeScheduledChange":
      return { action: "removeScheduledChange" }
  }
}
