import { CHAT_ROUTE } from "@/features/chat/constants"

export function chatRoute(chatId: string): string {
  return `${CHAT_ROUTE}/${chatId}`
}

export function isActiveChatRoute(pathname: string | null, chatId: string): boolean {
  return pathname === chatRoute(chatId)
}
