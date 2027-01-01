"use client"

import { useCallback, useRef, useState } from "react"

import type { ChatMessage } from "@/features/chat/interfaces"
import type { UseLocalMessagesReturn } from "@/features/chat/hooks/conversation/interfaces"

export function useLocalMessages(): UseLocalMessagesReturn {
  const [messages, setMessages] = useState<ChatMessage[]>([])
  const messagesRef = useRef<ChatMessage[]>([])

  const appendMessages = useCallback((newMessages: ChatMessage[]) => {
    const next = [...messagesRef.current, ...newMessages]
    messagesRef.current = next
    setMessages(next)
  }, [])

  const updateMessage = useCallback(
    (messageId: string, update: (message: ChatMessage) => ChatMessage) => {
      const next = messagesRef.current.map((message) =>
        message.id === messageId ? update(message) : message,
      )
      messagesRef.current = next
      setMessages(next)
    },
    [],
  )

  const reset = useCallback(() => {
    messagesRef.current = []
    setMessages([])
  }, [])

  return { messages, messagesRef, appendMessages, updateMessage, reset }
}
