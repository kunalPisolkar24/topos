"use client"

import { useCallback, useMemo } from "react"

import { useInfiniteQuery, useQueryClient } from "@tanstack/react-query"

import { listChats } from "@/features/chat/services/chats/list-chats"
import type { ChatListPage } from "@/features/chat/services/chats/interfaces"
import type { UseChatListReturn } from "@/features/chat/hooks/layout/sidebar/interfaces"

export function useChatList(): UseChatListReturn {
  const queryClient = useQueryClient()

  const query = useInfiniteQuery({
    queryKey: ["chat-list"],
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam }) => listChats(queryClient, pageParam),
    getNextPageParam: (lastPage: ChatListPage) => lastPage.nextCursor,
    staleTime: Infinity,
  })

  const chats = useMemo(
    () => (query.data ? query.data.pages.flatMap((page) => page.chats) : []),
    [query.data],
  )

  const { hasNextPage, isFetchingNextPage, fetchNextPage, refetch, isRefetching } = query
  const loadOlder = useCallback(() => {
    if (hasNextPage && !isFetchingNextPage) {
      void fetchNextPage()
    }
  }, [hasNextPage, isFetchingNextPage, fetchNextPage])
  const refetchChats = useCallback(() => {
    void refetch()
  }, [refetch])

  return {
    chats,
    isPending: query.isPending,
    loadError: query.error,
    hasOlder: query.hasNextPage ?? false,
    isLoadingOlder: query.isFetchingNextPage,
    isLoadingOlderError: query.isFetchNextPageError,
    loadOlder,
    refetchChats,
    isRefetchingChats: isRefetching,
  }
}
