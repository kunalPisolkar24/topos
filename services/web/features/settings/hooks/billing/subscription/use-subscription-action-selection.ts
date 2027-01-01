"use client"

import { useCallback, useState } from "react"

import type {
  SubscriptionActionOption,
  UseSubscriptionActionSelectionOptions,
  UseSubscriptionActionSelectionReturn,
} from "@/features/settings/hooks/billing/subscription/interfaces"
import type {
  PauseResumeChoice,
  ResumeWhen,
  SubscriptionActionKind,
  SubscriptionTiming,
} from "@/features/settings/hooks/billing/subscription/types"
import {
  canSubmitSubscriptionAction,
  initialResumeDateKey,
} from "@/features/settings/utils/billing/subscription/selection"

export function useSubscriptionActionSelection({
  subscription,
  actions,
}: UseSubscriptionActionSelectionOptions): UseSubscriptionActionSelectionReturn {
  const [selectedKind, setSelectedKind] = useState<SubscriptionActionKind | null>(null)
  const [timing, setTiming] = useState<SubscriptionTiming>("next_billing_period")
  const [pauseResume, setPauseResume] = useState<PauseResumeChoice>("manual")
  const [resumeWhen, setResumeWhen] = useState<ResumeWhen>("now")
  const [resumeDateKey, setResumeDateKey] = useState<string | null>(null)

  const selectedOption = actions.find((action) => action.kind === selectedKind) ?? null
  const canSubmit = canSubmitSubscriptionAction(
    selectedOption,
    pauseResume,
    resumeWhen,
    resumeDateKey,
  )

  const selectAction = useCallback(
    (option: SubscriptionActionOption) => {
      setSelectedKind(option.kind)
      setTiming(option.cancelTiming === "immediate-only" ? "immediately" : "next_billing_period")
      setPauseResume("manual")
      setResumeWhen(option.resumeMode === "date-only" ? "date" : "now")
      setResumeDateKey(initialResumeDateKey(option, subscription))
    },
    [subscription],
  )

  const resetSelection = useCallback(() => {
    setSelectedKind(null)
  }, [])

  return {
    selectedOption,
    timing,
    onTimingChange: setTiming,
    pauseResume,
    onPauseResumeChange: setPauseResume,
    resumeWhen,
    onResumeWhenChange: setResumeWhen,
    resumeDateKey,
    onResumeDateChange: setResumeDateKey,
    canSubmit,
    selectAction,
    resetSelection,
  }
}
