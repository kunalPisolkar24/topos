"use client"

import type {
  UseDeleteChatDialogOptions,
  UseDeleteChatDialogReturn,
} from "@/features/chat/hooks/actions/interfaces"
import { useDialogOpenChange } from "@/features/chat/hooks/actions/use-dialog-open-change"
import { useIsMobile } from "@/hooks/use-mobile"

export function useDeleteChatDialog({
  isPending,
  onClose,
}: UseDeleteChatDialogOptions): UseDeleteChatDialogReturn {
  const isMobile = useIsMobile()
  const { handleOpenChange } = useDialogOpenChange({ isPending, onClose })

  return { isMobile: Boolean(isMobile), handleOpenChange }
}
