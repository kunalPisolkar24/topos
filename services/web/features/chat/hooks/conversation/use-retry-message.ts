"use client"

import { useCallback } from "react"

import type {
  UseRetryMessageOptions,
  UseRetryMessageReturn,
} from "@/features/chat/hooks/conversation/interfaces"
import { createRunningAssistantMessage } from "@/features/chat/utils/analysis/apply-analysis-event"
import { findRetrySubmission } from "@/features/chat/utils/chat/find-retry-submission"

export function useRetryMessage({
  isRunning,
  messages,
  effectiveChatId,
  updateMessage,
  runFor,
}: UseRetryMessageOptions): UseRetryMessageReturn {
  const retry = useCallback(
    (messageId: string) => {
      if (isRunning) return

      const submission = findRetrySubmission(messages, messageId)
      if (!submission) return

      updateMessage(submission.assistantMessageId, () =>
        createRunningAssistantMessage(
          submission.assistantMessageId,
          submission.sourceMessageId,
          submission.model,
        ),
      )

      void runFor(submission.assistantMessageId, {
        text: submission.text,
        model: submission.model,
        chatId: effectiveChatId,
        userMessageId: submission.sourceMessageId,
        assistantMessageId: submission.assistantMessageId,
      })
    },
    [isRunning, messages, runFor, updateMessage, effectiveChatId],
  )

  return { retry }
}
