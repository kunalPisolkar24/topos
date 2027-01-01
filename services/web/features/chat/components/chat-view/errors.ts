export function chatLoadErrorMessage(error: Error): string {
  const code = (error as { code?: unknown }).code
  return typeof code === "string" && code ? code : error.message
}
