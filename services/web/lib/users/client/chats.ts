import { CHATS_PROCEDURES } from "../constants"
import type {
  ChatSummary,
  ChatSummaryResponse,
  GetChatHistoryResponse,
  ListChatsResponse,
  SaveAnalysisMessageInput,
  SaveUserMessageInput,
} from "../types"
import { toChatSummary } from "../utils/to-chat-summary"
import { call } from "./transport"

export async function createChat(
  sessionId: string,
  initialMessage: string,
): Promise<{ id: string }> {
  return call<{ id: string }>(
    `${CHATS_PROCEDURES}/CreateChat`,
    { initialMessage },
    { "X-Session-Id": sessionId },
  )
}

export async function saveUserMessage(
  sessionId: string,
  input: SaveUserMessageInput,
): Promise<void> {
  await call<object>(
    `${CHATS_PROCEDURES}/SaveUserMessage`,
    { chatId: input.chatId, content: input.content, messageId: input.messageId },
    { "X-Session-Id": sessionId },
  )
}

export async function saveAnalysisMessage(
  sessionId: string,
  input: SaveAnalysisMessageInput,
): Promise<void> {
  await call<object>(
    `${CHATS_PROCEDURES}/SaveAnalysisMessage`,
    {
      chatId: input.chatId,
      messageId: input.messageId,
      state: input.state,
      model: input.model,
      sourceMessageId: input.sourceMessageId,
      error: input.error,
      analysis: input.result,
    },
    { "X-Session-Id": sessionId },
  )
}

export async function getChatHistory(
  sessionId: string,
  chatId: string,
  options?: { cursor?: string; limit?: number },
): Promise<GetChatHistoryResponse> {
  return call<GetChatHistoryResponse>(
    `${CHATS_PROCEDURES}/GetChatHistory`,
    { chatId, cursor: options?.cursor ?? "", limit: options?.limit ?? 50 },
    { "X-Session-Id": sessionId },
  )
}

export async function listChats(
  sessionId: string,
  options?: { limit?: number; cursor?: string },
): Promise<{ chats: ChatSummary[]; nextCursor: string }> {
  const response = await call<ListChatsResponse>(
    `${CHATS_PROCEDURES}/ListChats`,
    { limit: options?.limit ?? 50, cursor: options?.cursor ?? "" },
    { "X-Session-Id": sessionId },
  )

  return {
    chats: (response.chats ?? []).map(toChatSummary).filter((chat) => chat.id.length > 0),
    nextCursor: response.nextCursor ?? "",
  }
}

export async function renameChat(
  sessionId: string,
  chatId: string,
  title: string,
): Promise<ChatSummary> {
  const response = await call<ChatSummaryResponse>(
    `${CHATS_PROCEDURES}/RenameChat`,
    { chatId, title },
    { "X-Session-Id": sessionId },
  )

  return toChatSummary(response)
}

export async function deleteChat(sessionId: string, chatId: string): Promise<void> {
  await call<object>(
    `${CHATS_PROCEDURES}/DeleteChat`,
    { chatId },
    { "X-Session-Id": sessionId },
  )
}
