import type { UserProfile } from "@/features/settings/interfaces"
import type { ProfileFormValues } from "@/features/settings/schemas/types"

export interface UseUpdateProfileReturn {
  updateProfile: (
    values: ProfileFormValues,
    options?: { onSuccess?: () => void },
  ) => void
  isPending: boolean
  errorMessage: string | null
  reset: () => void
}

export interface UseProfileSectionReturn {
  user: UserProfile | undefined
  isPending: boolean
  error: Error | null
  refetch: () => void
  isFetching: boolean
  isEditing: boolean
  isSaving: boolean
  errorMessage: string | null
  onSave: (values: ProfileFormValues) => void
  onStartEditing: () => void
  onCancelEditing: () => void
}
