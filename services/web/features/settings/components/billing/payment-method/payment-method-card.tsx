"use client"

import { CreditCard } from "lucide-react"

import { Button } from "@/components/ui/button"
import { ErrorPill } from "@/components/ui/error-pill"
import { Skeleton } from "@/components/ui/skeleton"
import { Spinner } from "@/components/ui/spinner"
import { usePaymentMethodCard } from "@/features/settings/hooks/billing/payment-method/use-payment-method-card"
import { publicEnv } from "@/lib/config/public-env"

export function PaymentMethodCardSkeleton() {
  return (
    <div className="rounded-xl border bg-card p-6">
      <Skeleton className="h-5 w-36" />
      <div className="mt-4 flex flex-wrap items-center gap-4">
        <Skeleton className="size-10 shrink-0" />
        <div className="min-w-0 flex-1 basis-48 space-y-2">
          <Skeleton className="h-4 w-44 max-w-full" />
          <Skeleton className="h-4 w-32 max-w-full" />
        </div>
        <Skeleton className="h-9 w-20" />
      </div>
    </div>
  )
}

export function PaymentMethodCard() {
  const { details, isPending, error, refetch, isRefetching, canUpdate, status, openUpdate } =
    usePaymentMethodCard()

  if (isPending) {
    return (
      <>
        <p role="status" className="sr-only">
          Loading payment method...
        </p>
        <div aria-hidden="true">
          <PaymentMethodCardSkeleton />
        </div>
      </>
    )
  }

  return (
    <div className="rounded-xl border bg-card p-6">
      <h3 className="text-base font-semibold">Payment method</h3>
      {error ? (
        <div className="mt-4">
          <ErrorPill onRetry={refetch} isRetrying={isRefetching}>
            Unable to load payment method.
          </ErrorPill>
        </div>
      ) : (
        <div className="mt-4 flex flex-wrap items-center gap-4">
          <span className="flex size-10 shrink-0 items-center justify-center rounded-lg bg-blue-500/10 text-blue-600 dark:text-blue-400">
            <CreditCard className="size-5" aria-hidden="true" />
          </span>
          {details ? (
            <div className="min-w-0 flex-1 basis-48 space-y-1">
              <p className="truncate text-sm font-medium">{details.title}</p>
              {details.subtitle ? (
                <p className="truncate text-sm text-muted-foreground">{details.subtitle}</p>
              ) : null}
            </div>
          ) : (
            <p className="min-w-0 flex-1 basis-48 text-sm text-muted-foreground">
              No payment method on file.
            </p>
          )}
          {canUpdate ? (
            <Button
              type="button"
              variant="outline"
              size="sm"
              disabled={status !== "idle" || !publicEnv.paddle.isConfigured}
              onClick={() => void openUpdate()}
            >
              {status === "idle" ? "Update" : "Updating..."}
              {status !== "idle" ? <Spinner /> : null}
            </Button>
          ) : null}
        </div>
      )}
    </div>
  )
}
