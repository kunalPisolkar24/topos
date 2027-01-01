import type { QueryClient } from "@tanstack/react-query"

import { fetchAuthedJson } from "@/features/settings/services/query-fetcher"

import type { ChatListPage } from "@/features/chat/services/chats/interfaces"

export async function listChats(
  queryClient: QueryClient,
  cursor?: string,
): Promise<ChatListPage> {
  const params = cursor ? `?cursor=${encodeURIComponent(cursor)}` : ""
  const response = await fetchAuthedJson<ChatListPage>(`/api/chat${params}`, queryClient)
  return { chats: response.chats, nextCursor: response.nextCursor || undefined }
}
