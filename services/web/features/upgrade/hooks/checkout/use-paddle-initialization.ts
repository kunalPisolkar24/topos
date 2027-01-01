"use client"

import { useEffect, useState } from "react"

import { notifyCheckoutLoadError } from "@/features/upgrade/hooks/checkout/errors"
import type { UsePaddleInitializationOptions } from "@/features/upgrade/hooks/checkout/interfaces"
import { initPaddle } from "@/features/upgrade/services/paddle"
import type { PaddleInitStatus } from "@/features/upgrade/types"
import { publicEnv } from "@/lib/config/public-env"

export function usePaddleInitialization({
  enabled,
}: UsePaddleInitializationOptions): PaddleInitStatus {
  const [status, setStatus] = useState<PaddleInitStatus>(() =>
    publicEnv.paddle.isConfigured ? "initializing" : "unconfigured",
  )

  useEffect(() => {
    if (!enabled || !publicEnv.paddle.isConfigured) return

    let cancelled = false
    initPaddle()
      .then((paddle) => {
        if (cancelled) return
        if (paddle) {
          setStatus("ready")
        } else {
          setStatus("unconfigured")
          notifyCheckoutLoadError()
        }
      })
      .catch(() => {
        if (cancelled) return
        setStatus("unconfigured")
        notifyCheckoutLoadError()
      })

    return () => {
      cancelled = true
    }
  }, [enabled])

  return status
}
