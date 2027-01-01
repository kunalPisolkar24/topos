import { MAX_CHAT_TITLE_LENGTH } from "../../constants"

export function titleCharacterCount(title: string): number {
  return [...title.trim()].length
}

export function toValidChatTitle(title: string): string | null {
  const trimmed = title.trim()

  if (trimmed.length === 0 || titleCharacterCount(trimmed) > MAX_CHAT_TITLE_LENGTH) {
    return null
  }

  return trimmed
}
