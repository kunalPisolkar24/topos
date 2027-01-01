"use client"

import { useCallback, useRef, useState } from "react"

import type { UseAcceptedChatIdReturn } from "@/features/chat/hooks/conversation/interfaces"

export function useAcceptedChatId(propChatId?: string): UseAcceptedChatIdReturn {
  const [acceptedChatId, setAcceptedChatId] = useState<string | undefined>(undefined)
  const acceptedChatIdRef = useRef<string | undefined>(undefined)

  const accept = useCallback((chatId: string) => {
    acceptedChatIdRef.current = chatId
    setAcceptedChatId(chatId)
  }, [])

  const reset = useCallback(() => {
    acceptedChatIdRef.current = undefined
    setAcceptedChatId(undefined)
  }, [])

  return {
    acceptedChatId,
    acceptedChatIdRef,
    effectiveChatId: propChatId ?? acceptedChatId,
    accept,
    reset,
  }
}
