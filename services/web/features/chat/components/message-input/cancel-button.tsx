import { Square } from "lucide-react"

import { Button } from "@/components/ui/button"

import type { CancelButtonProps } from "./interfaces"

export function CancelButton({ onClick }: CancelButtonProps) {
  return (
    <Button
      type="button"
      variant="outline"
      size="icon-circle"
      onClick={onClick}
      aria-label="Stop analysis"
    >
      <Square className="size-3.5 fill-current" aria-hidden="true" />
    </Button>
  )
}
