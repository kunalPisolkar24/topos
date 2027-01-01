import type { Dispatch, SetStateAction } from "react"

import type {
  ManageSubscriptionStep,
  PauseResumeChoice,
  ResumeWhen,
  SubscriptionActionKind,
  SubscriptionBadgeVariant,
  SubscriptionDisplayKind,
  SubscriptionTiming,
} from "@/features/settings/hooks/billing/subscription/types"
import type { SubscriptionManagementInput } from "@/features/settings/schemas/types"
import type { Subscription } from "@/lib/users/types"

export interface SubscriptionDisplay {
  kind: SubscriptionDisplayKind
  heading: string
  badgeLabel: string
  badgeVariant: SubscriptionBadgeVariant
  detail: string | null
  isPremium: boolean
  canManage: boolean
  showUpgrade: boolean
}

export interface SubscriptionActionOption {
  kind: SubscriptionActionKind
  title: string
  description: string
  resumeMode: "now-or-date" | "date-only" | null
  cancelTiming: "both" | "immediate-only" | null
}

export interface SubscriptionSuccessText {
  title: string
  description: string
}

export interface UseSubscriptionManagementReturn {
  submitManagement: (
    input: SubscriptionManagementInput,
    options?: { onSuccess?: () => void },
  ) => void
  isSubmitting: boolean
  errorMessage: string | null
  reset: () => void
}

export interface UseManageSubscriptionDialogOptions {
  subscription: Subscription | null
}

export interface UseManageSubscriptionDialogReturn {
  open: boolean
  onOpenChange: (open: boolean) => void
  step: ManageSubscriptionStep
  actions: SubscriptionActionOption[]
  selectedOption: SubscriptionActionOption | null
  timing: SubscriptionTiming
  onTimingChange: Dispatch<SetStateAction<SubscriptionTiming>>
  pauseResume: PauseResumeChoice
  onPauseResumeChange: Dispatch<SetStateAction<PauseResumeChoice>>
  resumeWhen: ResumeWhen
  onResumeWhenChange: Dispatch<SetStateAction<ResumeWhen>>
  resumeDateKey: string | null
  onResumeDateChange: Dispatch<SetStateAction<string | null>>
  canSubmit: boolean
  isSubmitting: boolean
  errorMessage: string | null
  onOpenManage: () => void
  onSelectAction: (option: SubscriptionActionOption) => void
  onBack: () => void
  onConfirm: () => void
}

export interface UseSubscriptionActionSelectionOptions {
  subscription: Subscription | null
  actions: SubscriptionActionOption[]
}

export interface UseSubscriptionActionSelectionReturn {
  selectedOption: SubscriptionActionOption | null
  timing: SubscriptionTiming
  onTimingChange: Dispatch<SetStateAction<SubscriptionTiming>>
  pauseResume: PauseResumeChoice
  onPauseResumeChange: Dispatch<SetStateAction<PauseResumeChoice>>
  resumeWhen: ResumeWhen
  onResumeWhenChange: Dispatch<SetStateAction<ResumeWhen>>
  resumeDateKey: string | null
  onResumeDateChange: Dispatch<SetStateAction<string | null>>
  canSubmit: boolean
  selectAction: (option: SubscriptionActionOption) => void
  resetSelection: () => void
}

export interface UsePlanCardOptions {
  hasPremiumUsage: boolean
}

export interface UsePlanCardReturn {
  subscription: Subscription | null
  display: SubscriptionDisplay
  onManageSubscription: () => void
  manageDialog: UseManageSubscriptionDialogReturn
}
