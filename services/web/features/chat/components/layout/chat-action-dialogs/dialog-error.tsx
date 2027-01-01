import type { DialogErrorProps } from "./interfaces"

export function DialogError({ message, isMobile }: DialogErrorProps) {
  if (!message) return null

  return (
    <p
      role="alert"
      className={isMobile ? "px-6 text-sm text-destructive" : "text-sm text-destructive"}
    >
      {message}
    </p>
  )
}
