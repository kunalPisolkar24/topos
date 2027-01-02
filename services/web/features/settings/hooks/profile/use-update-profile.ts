"use client"

import { useMutation, useQueryClient } from "@tanstack/react-query"
import { useSession } from "next-auth/react"

import { updateProfileErrorMessage } from "@/features/settings/hooks/profile/errors"
import type { UseUpdateProfileReturn } from "@/features/settings/hooks/profile/interfaces"
import { updateProfileMutation } from "@/features/settings/services/graphql-documents"
import { gqlFetch } from "@/features/settings/services/query-fetcher"
import { toProfileView } from "@/features/settings/utils/profile/to-profile-view"
import type { ProfileFormValues } from "@/features/settings/schemas/types"
import type { UserProfile } from "@/features/settings/interfaces"
import type { UsersServiceUserWire } from "@/lib/users/types"
import { toUsersServiceUser } from "@/lib/users/utils/to-user"

export function useUpdateProfile(): UseUpdateProfileReturn {
  const queryClient = useQueryClient()
  const { update } = useSession()

  const mutation = useMutation({
    retry: false,
    mutationFn: async (values: ProfileFormValues): Promise<UserProfile> => {
      const wire = await gqlFetch<UsersServiceUserWire>(
        updateProfileMutation,
        { input: values },
        queryClient,
      )
      return toProfileView(toUsersServiceUser(wire))
    },
    onSuccess: async (user) => {
      queryClient.setQueryData<UserProfile>(["me"], user)
      await update({ name: user.name })
    },
  })

  return {
    updateProfile: mutation.mutate,
    isPending: mutation.isPending,
    errorMessage: updateProfileErrorMessage(mutation.error),
    reset: mutation.reset,
  }
}
