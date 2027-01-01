"use client"

import { useCallback, useMemo } from "react"

import { useInfiniteQuery, useQueryClient } from "@tanstack/react-query"

import { getChatHistoryPage } from "@/features/chat/services/chats/get-chat-history"
import type { ChatHistoryPage } from "@/features/chat/services/chats/interfaces"
import type { UseChatHistoryReturn } from "@/features/chat/hooks/conversation/interfaces"

export function useChatHistory(chatId?: string): UseChatHistoryReturn {
  const queryClient = useQueryClient()

  const query = useInfiniteQuery({
    queryKey: ["chat", chatId ?? "new"],
    enabled: Boolean(chatId),
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam }) => getChatHistoryPage(queryClient, chatId!, pageParam),
    getNextPageParam: (lastPage: ChatHistoryPage) => lastPage.nextCursor,
    staleTime: 60_000,
  })

  const messages = useMemo(
    () =>
      query.data
        ? [...query.data.pages].reverse().flatMap((page) => page.messages)
        : [],
    [query.data],
  )

  const { hasNextPage, isFetchingNextPage, fetchNextPage } = query
  const loadOlder = useCallback(() => {
    if (hasNextPage && !isFetchingNextPage) {
      void fetchNextPage()
    }
  }, [hasNextPage, isFetchingNextPage, fetchNextPage])

  return {
    messages,
    isPending: query.isPending,
    loadError: query.error,
    hasOlder: query.hasNextPage ?? false,
    isLoadingOlder: query.isFetchingNextPage,
    loadOlder,
  }
}
