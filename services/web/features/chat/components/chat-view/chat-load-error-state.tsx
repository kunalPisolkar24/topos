import Link from "next/link"

import { Button } from "@/components/ui/button"
import { CHAT_ROUTE } from "@/features/chat/constants"

import type { ChatLoadErrorStateProps } from "./interfaces"

export function ChatLoadErrorState({ message }: ChatLoadErrorStateProps) {
  return (
    <div className="flex min-h-0 flex-1 flex-col items-center justify-center gap-4 px-4">
      <p role="alert" className="text-sm text-destructive">
        {message}
      </p>
      <Button type="button" variant="glass" size="sm" asChild>
        <Link href={CHAT_ROUTE}>Start a new chat</Link>
      </Button>
    </div>
  )
}
