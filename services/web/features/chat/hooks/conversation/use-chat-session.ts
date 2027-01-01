import { useEffect } from "react"

import type {
  UseChatSessionOptions,
  UseChatSessionReturn,
} from "@/features/chat/hooks/conversation/interfaces"
import { useAcceptedChatId } from "@/features/chat/hooks/conversation/use-accepted-chat-id"
import { useAnalysisStream } from "@/features/chat/hooks/conversation/use-analysis-stream"
import { useConversationMessages } from "@/features/chat/hooks/conversation/use-conversation-messages"
import { useRetryMessage } from "@/features/chat/hooks/conversation/use-retry-message"
import { useRunAnalysis } from "@/features/chat/hooks/conversation/use-run-analysis"
import { useSubmitMessage } from "@/features/chat/hooks/conversation/use-submit-message"

export function useChatSession(options?: UseChatSessionOptions): UseChatSessionReturn {
  const propChatId = options?.chatId

  const conversation = useConversationMessages(propChatId)
  const {
    acceptedChatIdRef,
    effectiveChatId,
    accept: acceptChatId,
    reset: resetAcceptedChatId,
  } = useAcceptedChatId(propChatId)
  const { isRunning, run, cancel } = useAnalysisStream()

  const { runFor } = useRunAnalysis({
    run,
    updateMessage: conversation.updateMessage,
    acceptChatId,
  })
  const { submit } = useSubmitMessage({
    isRunning,
    effectiveChatId,
    acceptedChatIdRef,
    localMessagesRef: conversation.localMessagesRef,
    appendMessages: conversation.appendMessages,
    seedChat: conversation.seedChat,
    runFor,
  })
  const { retry } = useRetryMessage({
    isRunning,
    messages: conversation.messages,
    effectiveChatId,
    updateMessage: conversation.updateMessage,
    runFor,
  })

  // The router can preserve this instance across /chat/[id] -> /chat
  // navigation; a missing chatId always means a brand-new chat.
  const { resetLocalMessages } = conversation
  useEffect(() => {
    if (propChatId === undefined) {
      resetLocalMessages()
      resetAcceptedChatId()
    }
  }, [propChatId, resetLocalMessages, resetAcceptedChatId])

  return {
    messages: conversation.messages,
    chatId: effectiveChatId,
    isPending: propChatId ? conversation.isPending : false,
    loadError: propChatId ? conversation.loadError : null,
    hasOlder: conversation.hasOlder,
    isLoadingOlder: conversation.isLoadingOlder,
    loadOlder: conversation.loadOlder,
    isAnalyzing: isRunning,
    submit,
    cancelAnalysis: cancel,
    retry,
  }
}
