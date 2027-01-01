"use client"

import { useMutation, useQueryClient } from "@tanstack/react-query"

import { toast } from "@/components/ui/toast"
import {
  subscriptionManagementErrorMessage,
  subscriptionSuccessText,
} from "@/features/settings/hooks/billing/subscription/errors"
import type { UseSubscriptionManagementReturn } from "@/features/settings/hooks/billing/subscription/interfaces"
import type { SubscriptionManagementInput } from "@/features/settings/schemas/types"
import { submitSubscriptionManagement } from "@/features/settings/services/billing/subscription-management"
import type { Subscription } from "@/lib/users/types"

export function useSubscriptionManagement(): UseSubscriptionManagementReturn {
  const queryClient = useQueryClient()

  const mutation = useMutation({
    retry: false,
    mutationFn: (input: SubscriptionManagementInput): Promise<Subscription> =>
      submitSubscriptionManagement(queryClient, input),
    onSuccess: (subscription, input) => {
      queryClient.setQueryData<Subscription | null>(["subscription"], subscription)
      void queryClient.invalidateQueries({ queryKey: ["usage"] })
      const text = subscriptionSuccessText(input)
      toast.add({
        title: text.title,
        description: text.description,
        type: "success",
      })
    },
  })

  return {
    submitManagement: mutation.mutate,
    isSubmitting: mutation.isPending,
    errorMessage: subscriptionManagementErrorMessage(mutation.error, mutation.variables),
    reset: mutation.reset,
  }
}
