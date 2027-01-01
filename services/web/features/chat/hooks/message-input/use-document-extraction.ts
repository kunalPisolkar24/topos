import { useMutation } from "@tanstack/react-query"
import { useRef, useState } from "react"
import type { ChangeEvent } from "react"

import { EXTRACTION_FAILED_MESSAGE } from "@/features/chat/hooks/message-input/errors"
import type {
  UseDocumentExtractionOptions,
  UseDocumentExtractionReturn,
} from "@/features/chat/hooks/message-input/interfaces"
import { extractDocument } from "@/features/chat/services/analysis/extract-document"

export function useDocumentExtraction({
  onTextExtracted,
}: UseDocumentExtractionOptions): UseDocumentExtractionReturn {
  const fileInputRef = useRef<HTMLInputElement>(null)
  const [error, setError] = useState<string | null>(null)

  const extraction = useMutation({
    mutationFn: extractDocument,
    onSuccess: ({ text }) => onTextExtracted(text),
    onError: (caught) =>
      setError(caught instanceof Error ? caught.message : EXTRACTION_FAILED_MESSAGE),
  })

  function openFilePicker() {
    setError(null)
    fileInputRef.current?.click()
  }

  function handleFileChange(event: ChangeEvent<HTMLInputElement>) {
    const file = event.target.files?.[0]
    event.target.value = ""

    if (!file) return

    setError(null)
    extraction.mutate(file)
  }

  function clearError() {
    setError(null)
  }

  return {
    fileInputRef,
    isExtracting: extraction.isPending,
    error,
    openFilePicker,
    handleFileChange,
    clearError,
  }
}
