"use client"

import type {
  UseDialogOpenChangeOptions,
  UseDialogOpenChangeReturn,
} from "@/features/chat/hooks/actions/interfaces"

export function useDialogOpenChange({
  isPending,
  onClose,
}: UseDialogOpenChangeOptions): UseDialogOpenChangeReturn {
  function handleOpenChange(open: boolean) {
    if (!open && !isPending) onClose()
  }

  return { handleOpenChange }
}
