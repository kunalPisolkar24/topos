import type { ChatSummary, ChatSummaryResponse } from "../types"

export function toChatSummary(summary: ChatSummaryResponse): ChatSummary {
  return {
    id: summary.id ?? "",
    title: summary.title?.trim() ? summary.title : "New chat",
    updatedAt: summary.updatedAt ?? null,
  }
}
