"use client"

import { Check } from "lucide-react"

import { Button } from "@/components/ui/button"

import type { OptionRowProps } from "./interfaces"

export function OptionRow({ title, description, selected, disabled, onSelect }: OptionRowProps) {
  return (
    <Button
      type="button"
      variant={selected ? "secondary" : "outline"}
      size="account"
      aria-pressed={selected}
      disabled={disabled}
      onClick={onSelect}
      className="w-full text-left whitespace-normal"
    >
      <span className="flex min-w-0 flex-1 flex-col gap-0.5">
        <span className="text-sm font-medium">{title}</span>
        <span className="text-xs font-normal text-muted-foreground">{description}</span>
      </span>
      {selected ? <Check className="size-4 shrink-0" aria-hidden="true" /> : null}
    </Button>
  )
}
