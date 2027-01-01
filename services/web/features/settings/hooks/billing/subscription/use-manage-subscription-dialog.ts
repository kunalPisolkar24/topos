"use client"

import { useCallback, useMemo, useState } from "react"

import type {
  SubscriptionActionOption,
  UseManageSubscriptionDialogOptions,
  UseManageSubscriptionDialogReturn,
} from "@/features/settings/hooks/billing/subscription/interfaces"
import type { ManageSubscriptionStep } from "@/features/settings/hooks/billing/subscription/types"
import { useSubscriptionActionSelection } from "@/features/settings/hooks/billing/subscription/use-subscription-action-selection"
import { useSubscriptionManagement } from "@/features/settings/hooks/billing/subscription/use-subscription-management"
import { buildSubscriptionManagementInput } from "@/features/settings/utils/billing/subscription/build-subscription-input"
import { getSubscriptionActions } from "@/features/settings/utils/billing/subscription-state"

export function useManageSubscriptionDialog({
  subscription,
}: UseManageSubscriptionDialogOptions): UseManageSubscriptionDialogReturn {
  const { submitManagement, isSubmitting, errorMessage, reset } = useSubscriptionManagement()
  const [isOpen, setIsOpen] = useState(false)
  const [step, setStep] = useState<ManageSubscriptionStep>("choose")

  const actions = useMemo(() => getSubscriptionActions(subscription), [subscription])
  const selection = useSubscriptionActionSelection({ subscription, actions })
  const { resetSelection } = selection

  const openManage = useCallback(() => {
    reset()
    resetSelection()
    setStep("choose")
    setIsOpen(true)
  }, [reset, resetSelection])

  const handleOpenChange = useCallback(
    (open: boolean) => {
      if (isSubmitting) return
      setIsOpen(open)
      if (!open) {
        setStep("choose")
        resetSelection()
      }
    },
    [isSubmitting, resetSelection],
  )

  const selectAction = useCallback(
    (option: SubscriptionActionOption) => {
      reset()
      selection.selectAction(option)
      setStep("configure")
    },
    [reset, selection],
  )

  const goBack = useCallback(() => {
    if (isSubmitting) return
    reset()
    setStep("choose")
    resetSelection()
  }, [isSubmitting, reset, resetSelection])

  const handleConfirm = useCallback(() => {
    const { selectedOption, canSubmit, timing, pauseResume, resumeWhen, resumeDateKey } =
      selection
    if (!selectedOption || !canSubmit) return

    const input = buildSubscriptionManagementInput(
      selectedOption,
      timing,
      pauseResume,
      resumeWhen,
      resumeDateKey,
    )
    if (!input) return

    submitManagement(input, {
      onSuccess: () => {
        setIsOpen(false)
        setStep("choose")
        resetSelection()
      },
    })
  }, [selection, submitManagement, resetSelection])

  return {
    open: isOpen,
    onOpenChange: handleOpenChange,
    step,
    actions,
    selectedOption: selection.selectedOption,
    timing: selection.timing,
    onTimingChange: selection.onTimingChange,
    pauseResume: selection.pauseResume,
    onPauseResumeChange: selection.onPauseResumeChange,
    resumeWhen: selection.resumeWhen,
    onResumeWhenChange: selection.onResumeWhenChange,
    resumeDateKey: selection.resumeDateKey,
    onResumeDateChange: selection.onResumeDateChange,
    canSubmit: selection.canSubmit,
    isSubmitting,
    errorMessage,
    onOpenManage: openManage,
    onSelectAction: selectAction,
    onBack: goBack,
    onConfirm: handleConfirm,
  }
}
