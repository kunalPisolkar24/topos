import type { ChatMessage } from "@/features/chat/interfaces"

export function buildMessageContentById(messages: ChatMessage[]): Map<string, string> {
  return new Map(messages.map((message) => [message.id, message.content]))
}
