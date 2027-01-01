"use client"

import { useCallback, useState } from "react"

import type { UseProfileSectionReturn } from "@/features/settings/hooks/profile/interfaces"
import { useMe } from "@/features/settings/hooks/use-me"
import { useUpdateProfile } from "@/features/settings/hooks/profile/use-update-profile"
import type { ProfileFormValues } from "@/features/settings/schemas/types"

export function useProfileSection(): UseProfileSectionReturn {
  const { data: user, isPending, error, refetch, isFetching } = useMe()
  const {
    updateProfile,
    isPending: isSaving,
    errorMessage,
    reset: resetUpdate,
  } = useUpdateProfile()
  const [isEditing, setIsEditing] = useState(false)

  const handleSave = useCallback(
    (values: ProfileFormValues) => {
      updateProfile(values, { onSuccess: () => setIsEditing(false) })
    },
    [updateProfile],
  )

  const handleStartEditing = useCallback(() => {
    setIsEditing(true)
  }, [])

  const handleCancelEditing = useCallback(() => {
    resetUpdate()
    setIsEditing(false)
  }, [resetUpdate])

  return {
    user,
    isPending,
    error,
    refetch,
    isFetching,
    isEditing,
    isSaving,
    errorMessage,
    onSave: handleSave,
    onStartEditing: handleStartEditing,
    onCancelEditing: handleCancelEditing,
  }
}
