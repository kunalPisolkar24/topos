import type { ChatMessage, RetrySubmission } from "@/features/chat/interfaces"

export function findRetrySubmission(
  messages: ChatMessage[],
  messageId: string,
): RetrySubmission | null {
  const assistant = messages.find((message) => message.id === messageId)
  if (
    !assistant ||
    assistant.role !== "assistant" ||
    (assistant.status !== "failed" && assistant.status !== "cancelled") ||
    !assistant.sourceMessageId ||
    !assistant.progress
  ) {
    return null
  }

  const source = messages.find((message) => message.id === assistant.sourceMessageId)
  if (!source || !source.content) return null

  return {
    assistantMessageId: assistant.id,
    sourceMessageId: assistant.sourceMessageId,
    text: source.content,
    model: assistant.progress.model,
  }
}
