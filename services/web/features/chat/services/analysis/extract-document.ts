import {
  DOCUMENT_UNAVAILABLE_MESSAGE,
  documentExtractionErrorMessage,
} from "@/features/chat/services/analysis/errors"
import type { ExtractDocumentResponse } from "@/features/chat/services/analysis/interfaces"

const EXTRACT_DOCUMENT_ENDPOINT = "/api/chat/extract"

export async function extractDocument(file: File): Promise<ExtractDocumentResponse> {
  const formData = new FormData()
  formData.append("file", file)

  let response: Response
  try {
    response = await fetch(EXTRACT_DOCUMENT_ENDPOINT, {
      method: "POST",
      body: formData,
    })
  } catch {
    throw new Error(DOCUMENT_UNAVAILABLE_MESSAGE)
  }

  const payload: unknown = await response.json().catch(() => null)

  if (!response.ok) {
    const message =
      payload !== null &&
      typeof payload === "object" &&
      "error" in payload &&
      typeof payload.error === "string"
        ? payload.error
        : (documentExtractionErrorMessage(response.status) ?? DOCUMENT_UNAVAILABLE_MESSAGE)
    throw new Error(message)
  }

  if (
    payload === null ||
    typeof payload !== "object" ||
    !("text" in payload) ||
    typeof payload.text !== "string"
  ) {
    throw new Error(DOCUMENT_UNAVAILABLE_MESSAGE)
  }

  return {
    text: payload.text,
    truncated: "truncated" in payload && payload.truncated === true,
  }
}
