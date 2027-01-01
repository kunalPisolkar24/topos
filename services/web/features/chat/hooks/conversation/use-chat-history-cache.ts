"use client"

import { useCallback } from "react"

import type { InfiniteData } from "@tanstack/react-query"
import { useQueryClient } from "@tanstack/react-query"

import type { ChatMessage } from "@/features/chat/interfaces"
import type { UseChatHistoryCacheReturn } from "@/features/chat/hooks/conversation/interfaces"
import type { ChatHistoryPage } from "@/features/chat/services/chats/interfaces"

export function useChatHistoryCache(): UseChatHistoryCacheReturn {
  const queryClient = useQueryClient()

  const appendMessages = useCallback(
    (chatId: string, newMessages: ChatMessage[]) => {
      queryClient.setQueryData<InfiniteData<ChatHistoryPage>>(["chat", chatId], (old) => {
        if (!old) {
          return { pages: [{ messages: newMessages }], pageParams: [undefined] }
        }
        const [firstPage, ...restPages] = old.pages
        return {
          pages: [
            { ...firstPage, messages: [...firstPage.messages, ...newMessages] },
            ...restPages,
          ],
          pageParams: old.pageParams,
        }
      })
    },
    [queryClient],
  )

  const updateMessage = useCallback(
    (chatId: string, messageId: string, update: (message: ChatMessage) => ChatMessage) => {
      queryClient.setQueryData<InfiniteData<ChatHistoryPage>>(["chat", chatId], (old) =>
        old
          ? {
              ...old,
              pages: old.pages.map((page) => ({
                ...page,
                messages: page.messages.map((message) =>
                  message.id === messageId ? update(message) : message,
                ),
              })),
            }
          : old,
      )
    },
    [queryClient],
  )

  const seedChat = useCallback(
    (chatId: string, messages: ChatMessage[]) => {
      queryClient.setQueryData<InfiniteData<ChatHistoryPage>>(["chat", chatId], {
        pages: [{ messages }],
        pageParams: [undefined],
      })
    },
    [queryClient],
  )

  return { appendMessages, updateMessage, seedChat }
}
