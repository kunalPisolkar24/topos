import { ArrowRight02Icon } from "@hugeicons/core-free-icons"
import { HugeiconsIcon } from "@hugeicons/react"

import { Button } from "@/components/ui/button"

import type { SubmitButtonProps } from "./interfaces"

export function SubmitButton({ disabled, onClick }: SubmitButtonProps) {
  return (
    <Button
      type="button"
      variant="brand"
      size="icon-circle"
      disabled={disabled}
      onClick={onClick}
      aria-label="Send message"
    >
      <HugeiconsIcon
        icon={ArrowRight02Icon}
        size={20}
        strokeWidth={2.5}
        aria-hidden="true"
        className="-rotate-90"
      />
    </Button>
  )
}
