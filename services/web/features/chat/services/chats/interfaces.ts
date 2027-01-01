import type { ChatMessage } from "@/features/chat/interfaces"
import type { ChatSummary } from "@/lib/users/types"

export interface ChatHistoryPage {
  messages: ChatMessage[]
  nextCursor?: string
}

export interface ChatListPage {
  chats: ChatSummary[]
  nextCursor?: string
}

export interface RenameChatResponse {
  chat: ChatSummary
}
