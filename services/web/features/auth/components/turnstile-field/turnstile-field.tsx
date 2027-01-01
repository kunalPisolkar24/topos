"use client"

import { Alert, AlertDescription } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import { ErrorPill } from "@/components/ui/error-pill"
import { TurnstileWidget } from "@/components/ui/turnstile"
import { AUTH_COPY } from "@/features/auth/constants"

import type { TurnstileFieldProps } from "./interfaces"

export function TurnstileField({ turnstile }: TurnstileFieldProps) {
  const {
    key,
    siteKey,
    isConfigured,
    errorMessage,
    onVerify,
    onError,
    onExpire,
    onTimeout,
    reset,
  } = turnstile

  return (
    <div className="flex w-full flex-col items-center gap-2">
      {isConfigured ? (
        <TurnstileWidget
          key={key}
          siteKey={siteKey}
          onVerify={onVerify}
          onError={onError}
          onExpire={onExpire}
          onTimeout={onTimeout}
        />
      ) : (
        <Alert variant="destructive" className="w-full">
          <AlertDescription>{errorMessage}</AlertDescription>
        </Alert>
      )}
      {errorMessage && isConfigured ? (
        <div className="flex w-full flex-col items-center gap-2">
          <ErrorPill>{errorMessage}</ErrorPill>
          <Button type="button" variant="outline" size="sm" onClick={reset}>
            {AUTH_COPY.turnstile.retry}
          </Button>
        </div>
      ) : null}
    </div>
  )
}
