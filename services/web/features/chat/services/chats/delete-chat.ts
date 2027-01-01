import type { QueryClient } from "@tanstack/react-query"

import { fetchAuthedJson } from "@/features/settings/services/query-fetcher"

export async function deleteChat(
  queryClient: QueryClient,
  chatId: string,
): Promise<void> {
  await fetchAuthedJson<{ ok: true }>(`/api/chat/${chatId}`, queryClient, {
    method: "DELETE",
  })
}
