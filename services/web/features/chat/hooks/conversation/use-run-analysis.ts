"use client"

import { useCallback } from "react"

import { useQueryClient } from "@tanstack/react-query"

import { STREAM_FAILED_MESSAGE, isAbortError } from "@/features/chat/hooks/conversation/errors"
import type {
  UseRunAnalysisOptions,
  UseRunAnalysisReturn,
} from "@/features/chat/hooks/conversation/interfaces"
import type { StreamAnalysisInput } from "@/features/chat/services/analysis/types"
import {
  applyAnalysisEvent,
  failAnalysisMessage,
} from "@/features/chat/utils/analysis/apply-analysis-event"

export function useRunAnalysis({
  run,
  updateMessage,
  acceptChatId,
}: UseRunAnalysisOptions): UseRunAnalysisReturn {
  const queryClient = useQueryClient()

  const runFor = useCallback(
    async (
      assistantMessageId: string,
      submission: StreamAnalysisInput,
      onAccepted?: (chatId: string) => void,
    ) => {
      try {
        await run(submission, (event) => {
          if (event.type === "accepted") {
            acceptChatId(event.chatId)
            void queryClient.invalidateQueries({ queryKey: ["chat-list"] })
            if (event.userMessageId !== submission.userMessageId) {
              updateMessage(assistantMessageId, (message) => ({
                ...message,
                sourceMessageId: event.userMessageId,
              }))
              updateMessage(submission.userMessageId, (message) => ({
                ...message,
                id: event.userMessageId,
              }))
            }
            onAccepted?.(event.chatId)
            return
          }
          if (event.type === "final" || event.type === "error") {
            void queryClient.invalidateQueries({ queryKey: ["usage"] })
          }
          updateMessage(assistantMessageId, (message) =>
            applyAnalysisEvent(message, event),
          )
        })
      } catch (error) {
        if (isAbortError(error)) {
          updateMessage(assistantMessageId, (message) =>
            failAnalysisMessage(message, "cancelled"),
          )
        } else {
          updateMessage(assistantMessageId, (message) =>
            failAnalysisMessage(
              message,
              "failed",
              error instanceof Error ? error.message : STREAM_FAILED_MESSAGE,
            ),
          )
        }
      }
    },
    [run, updateMessage, queryClient, acceptChatId],
  )

  return { runFor }
}
