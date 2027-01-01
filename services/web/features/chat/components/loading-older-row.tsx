import { Loader2 } from "lucide-react"

import type { LoadingOlderRowProps } from "@/features/chat/components/interfaces"

export function LoadingOlderRow({ label }: LoadingOlderRowProps) {
  return (
    <div
      role="status"
      className="flex items-center justify-center gap-2 py-2 text-sm text-muted-foreground"
    >
      <Loader2 className="size-4 animate-spin" aria-hidden="true" />
      {label}
    </div>
  )
}
