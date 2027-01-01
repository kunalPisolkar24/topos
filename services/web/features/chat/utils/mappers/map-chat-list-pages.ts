import type { InfiniteData } from "@tanstack/react-query"

import type { ChatSummary } from "@/lib/users/types"

import type { ChatListPage } from "@/features/chat/services/chats/interfaces"

export function mapChatListPages(
  data: InfiniteData<ChatListPage> | undefined,
  mapChats: (chats: ChatSummary[]) => ChatSummary[],
): InfiniteData<ChatListPage> | undefined {
  if (!data) {
    return data
  }
  return {
    ...data,
    pages: data.pages.map((page) => ({ ...page, chats: mapChats(page.chats) })),
  }
}
