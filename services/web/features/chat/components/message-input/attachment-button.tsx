import { AttachmentIcon } from "@hugeicons/core-free-icons"
import { HugeiconsIcon } from "@hugeicons/react"

import { Button } from "@/components/ui/button"
import { Spinner } from "@/components/ui/spinner"
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip"

import type { AttachmentButtonProps } from "./interfaces"

export function AttachmentButton({ isExtracting, disabled, onClick }: AttachmentButtonProps) {
  return (
    <Tooltip>
      <TooltipTrigger asChild>
        <Button
          type="button"
          variant="outline"
          size="icon-circle"
          disabled={disabled}
          onClick={onClick}
          aria-label="Attach a document"
        >
          {isExtracting ? (
            <Spinner />
          ) : (
            <HugeiconsIcon icon={AttachmentIcon} size={20} aria-hidden="true" />
          )}
        </Button>
      </TooltipTrigger>
      <TooltipContent>Attach PDF, DOCX, or TXT</TooltipContent>
    </Tooltip>
  )
}
