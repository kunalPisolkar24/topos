"use client"

import { useCallback } from "react"

import { useRouter } from "next/navigation"

import type { MessageSubmission } from "@/features/chat/interfaces"
import type {
  UseSubmitMessageOptions,
  UseSubmitMessageReturn,
} from "@/features/chat/hooks/conversation/interfaces"
import { createRunningAssistantMessage } from "@/features/chat/utils/analysis/apply-analysis-event"
import { chatRoute } from "@/features/chat/utils/chat/chat-route"

export function useSubmitMessage({
  isRunning,
  effectiveChatId,
  acceptedChatIdRef,
  localMessagesRef,
  appendMessages,
  seedChat,
  runFor,
}: UseSubmitMessageOptions): UseSubmitMessageReturn {
  const router = useRouter()

  const submit = useCallback(
    (submission: MessageSubmission) => {
      if (isRunning) return

      const userMessageId = crypto.randomUUID()
      const assistantMessageId = crypto.randomUUID()
      const isNewChat = !effectiveChatId

      appendMessages([
        { id: userMessageId, role: "user", content: submission.text },
        createRunningAssistantMessage(assistantMessageId, userMessageId, submission.model),
      ])

      void (async () => {
        await runFor(assistantMessageId, {
          ...submission,
          chatId: effectiveChatId,
          userMessageId,
          assistantMessageId,
        })
        if (isNewChat && acceptedChatIdRef.current) {
          const newChatId = acceptedChatIdRef.current
          seedChat(newChatId, localMessagesRef.current)
          router.replace(chatRoute(newChatId))
        }
      })()
    },
    [
      isRunning,
      runFor,
      appendMessages,
      effectiveChatId,
      acceptedChatIdRef,
      seedChat,
      localMessagesRef,
      router,
    ],
  )

  return { submit }
}
