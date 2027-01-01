"use client"

import { useState } from "react"

import type { UseTransactionFilterMenuReturn } from "@/features/settings/hooks/billing/transactions/interfaces"
import { useMe } from "@/features/settings/hooks/use-me"
import { fromDateKey, toDateKey } from "@/features/settings/utils/date-key"

export function useTransactionFilterMenu(): UseTransactionFilterMenuReturn {
  const [open, setOpen] = useState(false)
  const [hasOpened, setHasOpened] = useState(false)

  const meQuery = useMe({ enabled: hasOpened })
  const createdAt = meQuery.data?.createdAt ? new Date(meQuery.data.createdAt) : undefined
  const minDate =
    createdAt && !Number.isNaN(createdAt.getTime())
      ? fromDateKey(toDateKey(createdAt))
      : undefined

  function handleOpenChange(next: boolean) {
    setOpen(next)
    if (next) setHasOpened(true)
  }

  return { open, onOpenChange: handleOpenChange, minDate }
}
