import type {
  SubscriptionActionOption,
  SubscriptionDisplay,
  UseManageSubscriptionDialogReturn,
} from "@/features/settings/hooks/billing/subscription/interfaces"
import type {
  PauseResumeChoice,
  ResumeWhen,
  SubscriptionTiming,
} from "@/features/settings/hooks/billing/subscription/types"
import type { Subscription, Usage } from "@/lib/users/types"

export interface UsageStatsProps {
  usage: Usage
}

export interface PlanCardProps {
  usage: Usage
  subscription: Subscription | null
  display: SubscriptionDisplay
  onUpgrade: () => void
  onManageSubscription: () => void
  manageDialog: UseManageSubscriptionDialogReturn
}

export interface ManageSubscriptionDialogProps {
  dialog: UseManageSubscriptionDialogReturn
}

export interface ActionOptionButtonProps {
  option: SubscriptionActionOption
  disabled: boolean
  onSelect: (option: SubscriptionActionOption) => void
}

export interface ManageSubscriptionFormProps {
  isMobile: boolean
  option: SubscriptionActionOption
  timing: SubscriptionTiming
  onTimingChange: (timing: SubscriptionTiming) => void
  pauseResume: PauseResumeChoice
  onPauseResumeChange: (choice: PauseResumeChoice) => void
  resumeWhen: ResumeWhen
  onResumeWhenChange: (when: ResumeWhen) => void
  resumeDateKey: string | null
  onResumeDateChange: (dateKey: string | null) => void
  canSubmit: boolean
  isSubmitting: boolean
  errorMessage: string | null
  onBack: () => void
  onConfirm: () => void
}

export interface OptionRowProps {
  title: string
  description: string
  selected: boolean
  disabled: boolean
  onSelect: () => void
}

export interface TimingOptionsProps {
  timing: SubscriptionTiming
  onTimingChange: (timing: SubscriptionTiming) => void
  disabled: boolean
  immediateDescription: string
}

export interface ResumeDateFieldProps {
  value: string | null
  onChange: (dateKey: string | null) => void
  disabled: boolean
}
