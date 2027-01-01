"use client"

import { Button } from "@/components/ui/button"

import type { TransactionEmptyStateProps } from "./interfaces"

export function TransactionEmptyState({
  title,
  description,
  actionLabel,
  onAction,
}: TransactionEmptyStateProps) {
  return (
    <div className="flex flex-col items-center gap-2 rounded-md border border-dashed px-4 py-10 text-center">
      <p className="text-sm font-medium">{title}</p>
      <p className="text-sm text-muted-foreground">{description}</p>
      {actionLabel && onAction ? (
        <Button type="button" variant="outline" size="sm" className="mt-2" onClick={onAction}>
          {actionLabel}
        </Button>
      ) : null}
    </div>
  )
}
