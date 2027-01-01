"use client"

import type { InfiniteData } from "@tanstack/react-query"
import { useMutation, useQueryClient } from "@tanstack/react-query"

import {
  DELETE_CHAT_FAILED_MESSAGE,
  chatActionErrorMessage,
} from "@/features/chat/hooks/actions/errors"
import { deleteChat } from "@/features/chat/services/chats/delete-chat"
import type { ChatListPage } from "@/features/chat/services/chats/interfaces"
import { mapChatListPages } from "@/features/chat/utils/mappers/map-chat-list-pages"
import type { UseDeleteChatReturn } from "@/features/chat/hooks/actions/interfaces"

export function useDeleteChat(): UseDeleteChatReturn {
  const queryClient = useQueryClient()

  const mutation = useMutation({
    retry: false,
    mutationFn: (chatId: string) => deleteChat(queryClient, chatId),
    onSuccess: (_data, chatId) => {
      queryClient.setQueryData<InfiniteData<ChatListPage>>(["chat-list"], (data) =>
        mapChatListPages(data, (chats) => chats.filter((chat) => chat.id !== chatId)),
      )
      queryClient.removeQueries({ queryKey: ["chat", chatId] })
    },
  })

  return {
    deleteChat: mutation.mutateAsync,
    isPending: mutation.isPending,
    errorMessage: mutation.error
      ? chatActionErrorMessage(
          mutation.error,
          DELETE_CHAT_FAILED_MESSAGE,
        )
      : null,
    reset: mutation.reset,
  }
}
