"use client"

import { useState } from "react"
import type { ChangeEvent, FocusEvent, FormEvent } from "react"

import type {
  UseRenameChatDialogOptions,
  UseRenameChatDialogReturn,
} from "@/features/chat/hooks/actions/interfaces"
import { useDialogOpenChange } from "@/features/chat/hooks/actions/use-dialog-open-change"
import { titleCharacterCount, toValidChatTitle } from "@/features/chat/utils/chat/chat-title"
import { useIsMobile } from "@/hooks/use-mobile"

export function useRenameChatDialog({
  chat,
  isPending,
  onClose,
  onSubmit,
}: UseRenameChatDialogOptions): UseRenameChatDialogReturn {
  const isMobile = useIsMobile()
  const [draftTitle, setDraftTitle] = useState(chat.title)

  const validTitle = toValidChatTitle(draftTitle)
  const canSubmit = validTitle !== null && validTitle !== chat.title && !isPending

  const { handleOpenChange } = useDialogOpenChange({ isPending, onClose })

  function handleTitleChange(event: ChangeEvent<HTMLInputElement>) {
    setDraftTitle(event.target.value)
  }

  function handleTitleFocus(event: FocusEvent<HTMLInputElement>) {
    event.target.select()
  }

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (canSubmit) onSubmit(validTitle)
  }

  return {
    isMobile: Boolean(isMobile),
    draftTitle,
    titleCount: titleCharacterCount(draftTitle),
    canSubmit,
    handleTitleChange,
    handleTitleFocus,
    handleSubmit,
    handleOpenChange,
  }
}
