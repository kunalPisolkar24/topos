"use client"

import type { InfiniteData } from "@tanstack/react-query"
import { useMutation, useQueryClient } from "@tanstack/react-query"

import {
  RENAME_CHAT_FAILED_MESSAGE,
  chatActionErrorMessage,
} from "@/features/chat/hooks/actions/errors"
import { renameChat } from "@/features/chat/services/chats/rename-chat"
import type { ChatListPage } from "@/features/chat/services/chats/interfaces"
import { mapChatListPages } from "@/features/chat/utils/mappers/map-chat-list-pages"
import type { UseRenameChatReturn } from "@/features/chat/hooks/actions/interfaces"

export function useRenameChat(): UseRenameChatReturn {
  const queryClient = useQueryClient()

  const mutation = useMutation({
    retry: false,
    mutationFn: (input: { chatId: string; title: string }) =>
      renameChat(queryClient, input.chatId, input.title),
    onSuccess: (summary) => {
      queryClient.setQueryData<InfiniteData<ChatListPage>>(["chat-list"], (data) =>
        mapChatListPages(data, (chats) =>
          chats.map((chat) => (chat.id === summary.id ? summary : chat)),
        ),
      )
    },
  })

  return {
    renameChat: mutation.mutateAsync,
    isPending: mutation.isPending,
    errorMessage: mutation.error
      ? chatActionErrorMessage(
          mutation.error,
          RENAME_CHAT_FAILED_MESSAGE,
        )
      : null,
    reset: mutation.reset,
  }
}
