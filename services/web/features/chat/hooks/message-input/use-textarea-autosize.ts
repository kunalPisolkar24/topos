import { useEffect } from "react"
import type { RefObject } from "react"

export function useTextareaAutosize(
  textareaRef: RefObject<HTMLTextAreaElement | null>,
  value: string,
) {
  useEffect(() => {
    const textarea = textareaRef.current
    if (!textarea) return

    textarea.style.height = "auto"
    textarea.style.height = `${textarea.scrollHeight}px`
  }, [textareaRef, value])
}
