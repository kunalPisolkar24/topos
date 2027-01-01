import type { ProfileFormValues } from "@/features/settings/schemas/types"
import type { UserProfile } from "@/features/settings/interfaces"

export interface ProfileFormProps {
  initialValues: ProfileFormValues
  onSubmit: (values: ProfileFormValues) => void
  onCancel: () => void
  isPending: boolean
  errorMessage: string | null
  isMobile: boolean
}

export interface ProfileDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  initialValues: ProfileFormValues
  onSubmit: (values: ProfileFormValues) => void
  isPending: boolean
  errorMessage: string | null
}

export interface ProfileSummaryProps {
  user: UserProfile
  onEdit: () => void
}
