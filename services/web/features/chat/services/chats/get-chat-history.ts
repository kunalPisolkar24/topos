import type { QueryClient } from "@tanstack/react-query"

import { fetchAuthedJson } from "@/features/settings/services/query-fetcher"

import type { ChatHistoryPage } from "@/features/chat/services/chats/interfaces"

export async function getChatHistoryPage(
  queryClient: QueryClient,
  chatId: string,
  cursor?: string,
): Promise<ChatHistoryPage> {
  const params = cursor ? `?cursor=${encodeURIComponent(cursor)}` : ""
  return fetchAuthedJson<ChatHistoryPage>(
    `/api/chat/${encodeURIComponent(chatId)}${params}`,
    queryClient,
  )
}
