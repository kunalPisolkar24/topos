import type { QueryClient } from "@tanstack/react-query"

import { fetchAuthedJson } from "@/features/settings/services/query-fetcher"
import type { ChatSummary } from "@/lib/users/types"

import type { RenameChatResponse } from "@/features/chat/services/chats/interfaces"

export async function renameChat(
  queryClient: QueryClient,
  chatId: string,
  title: string,
): Promise<ChatSummary> {
  const response = await fetchAuthedJson<RenameChatResponse>(
    `/api/chat/${chatId}`,
    queryClient,
    {
      method: "PATCH",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ title }),
    },
  )

  return response.chat
}
