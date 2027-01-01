"use client"

import { useCallback, useState } from "react"

import { turnstileErrorMessage } from "@/features/auth/hooks/turnstile/errors"
import type { UseTurnstileReturn } from "@/features/auth/hooks/turnstile/interfaces"
import { publicEnv } from "@/lib/config/public-env"

export function useTurnstile(): UseTurnstileReturn {
  const [token, setToken] = useState<string | null>(null)
  const [key, setKey] = useState(0)
  const [errorCode, setErrorCode] = useState<string | null>(null)

  const { siteKey, isConfigured } = publicEnv.turnstile

  const reset = useCallback(() => {
    setToken(null)
    setErrorCode(null)
    setKey((current) => current + 1)
  }, [])

  const onVerify = useCallback((newToken: string) => {
    setToken(newToken)
    setErrorCode(null)
  }, [])

  const onError = useCallback((error: string) => {
    setToken(null)
    setErrorCode(error || "unknown")
  }, [])

  const onExpire = useCallback(() => {
    setToken(null)
    setErrorCode("expired")
  }, [])

  const onTimeout = useCallback(() => {
    setToken(null)
    setErrorCode("timeout")
  }, [])

  const errorMessage = turnstileErrorMessage(errorCode, isConfigured)

  return {
    token,
    key,
    siteKey,
    isConfigured,
    errorCode,
    errorMessage,
    onVerify,
    onError,
    onExpire,
    onTimeout,
    reset,
  }
}
