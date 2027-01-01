"use client"

import { useCallback } from "react"

import type { ChatMessage } from "@/features/chat/interfaces"
import type { UseConversationMessagesReturn } from "@/features/chat/hooks/conversation/interfaces"
import { useChatHistory } from "@/features/chat/hooks/conversation/use-chat-history"
import { useChatHistoryCache } from "@/features/chat/hooks/conversation/use-chat-history-cache"
import { useLocalMessages } from "@/features/chat/hooks/conversation/use-local-messages"

export function useConversationMessages(
  propChatId?: string,
): UseConversationMessagesReturn {
  const {
    messages: localMessages,
    messagesRef: localMessagesRef,
    appendMessages: appendLocalMessages,
    updateMessage: updateLocalMessage,
    reset: resetLocalMessages,
  } = useLocalMessages()
  const { appendMessages: appendToCache, updateMessage: updateInCache, seedChat } =
    useChatHistoryCache()
  const history = useChatHistory(propChatId)

  const appendMessages = useCallback(
    (newMessages: ChatMessage[]) => {
      if (propChatId) {
        appendToCache(propChatId, newMessages)
      } else {
        appendLocalMessages(newMessages)
      }
    },
    [propChatId, appendToCache, appendLocalMessages],
  )

  const updateMessage = useCallback(
    (messageId: string, update: (message: ChatMessage) => ChatMessage) => {
      if (propChatId) {
        updateInCache(propChatId, messageId, update)
      } else {
        updateLocalMessage(messageId, update)
      }
    },
    [propChatId, updateInCache, updateLocalMessage],
  )

  return {
    messages: propChatId ? history.messages : localMessages,
    localMessagesRef,
    appendMessages,
    updateMessage,
    seedChat,
    resetLocalMessages,
    isPending: history.isPending,
    loadError: history.loadError,
    hasOlder: history.hasOlder,
    isLoadingOlder: history.isLoadingOlder,
    loadOlder: history.loadOlder,
  }
}
