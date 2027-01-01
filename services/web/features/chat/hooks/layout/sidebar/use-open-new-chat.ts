"use client"

import { useCallback } from "react"

import { usePathname, useRouter } from "next/navigation"

import { CHAT_ROUTE } from "@/features/chat/constants"
import type { UseOpenNewChatOptions } from "@/features/chat/hooks/layout/sidebar/interfaces"
import type { OpenNewChatHandler } from "@/features/chat/hooks/layout/sidebar/types"

export function useOpenNewChat(options?: UseOpenNewChatOptions): OpenNewChatHandler {
  const router = useRouter()
  const pathname = usePathname()
  const onNavigate = options?.onNavigate

  return useCallback(() => {
    onNavigate?.()
    if (pathname !== CHAT_ROUTE) router.push(CHAT_ROUTE)
  }, [onNavigate, pathname, router])
}
