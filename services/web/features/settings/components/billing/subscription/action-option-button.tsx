"use client"

import { Ban, Pause, Play, Undo2, type LucideIcon } from "lucide-react"

import { Button } from "@/components/ui/button"
import type { SubscriptionActionKind } from "@/features/settings/hooks/billing/subscription/types"

import type { ActionOptionButtonProps } from "./interfaces"

const ACTION_ICONS: Record<SubscriptionActionKind, LucideIcon> = {
  pause: Pause,
  resume: Play,
  cancel: Ban,
  removeScheduledChange: Undo2,
}

export function ActionOptionButton({ option, disabled, onSelect }: ActionOptionButtonProps) {
  const Icon = ACTION_ICONS[option.kind]

  return (
    <Button
      type="button"
      variant="outline"
      size="account"
      disabled={disabled}
      onClick={() => onSelect(option)}
      className="w-full text-left whitespace-normal"
    >
      <Icon className="mt-0.5 size-4 shrink-0" aria-hidden="true" />
      <span className="flex min-w-0 flex-1 flex-col gap-0.5">
        <span className="text-sm font-medium">{option.title}</span>
        <span className="text-xs font-normal text-muted-foreground">{option.description}</span>
      </span>
    </Button>
  )
}
