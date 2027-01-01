"use client"

import { useEffect, useRef } from "react"

import { LOAD_OLDER_SENTINEL_ROOT_MARGIN } from "@/features/chat/hooks/constants"
import type { UseLoadOlderSentinelOptions } from "@/features/chat/hooks/interfaces"

export function useLoadOlderSentinel({ enabled, onLoadOlder }: UseLoadOlderSentinelOptions) {
  const sentinelRef = useRef<HTMLDivElement | null>(null)

  useEffect(() => {
    const element = sentinelRef.current
    if (!element || !enabled || !onLoadOlder) return

    const observer = new IntersectionObserver(
      (entries) => {
        if (entries.some((entry) => entry.isIntersecting)) {
          onLoadOlder()
        }
      },
      { rootMargin: LOAD_OLDER_SENTINEL_ROOT_MARGIN },
    )
    observer.observe(element)
    return () => observer.disconnect()
  }, [enabled, onLoadOlder])

  return sentinelRef
}
