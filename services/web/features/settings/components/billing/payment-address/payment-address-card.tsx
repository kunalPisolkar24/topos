"use client"

import { MapPin } from "lucide-react"
import dynamic from "next/dynamic"

import { Button } from "@/components/ui/button"
import { ErrorPill } from "@/components/ui/error-pill"
import { Skeleton } from "@/components/ui/skeleton"
import { PaymentAddressDetails } from "@/features/settings/components/billing/payment-address/payment-address-details"
import { usePaymentAddressCard } from "@/features/settings/hooks/billing/payment-address/use-payment-address-card"

const PaymentAddressDialog = dynamic(
  () =>
    import("@/features/settings/components/billing/payment-address/payment-address-dialog").then(
      (mod) => mod.PaymentAddressDialog,
    ),
  { ssr: false },
)

export function PaymentAddressCardSkeleton() {
  return (
    <div className="rounded-xl border bg-card p-6">
      <Skeleton className="h-5 w-36" />
      <div className="mt-4 flex flex-wrap items-start gap-4">
        <Skeleton className="size-10 shrink-0" />
        <div className="min-w-0 flex-1 basis-48 space-y-2">
          <Skeleton className="h-4 w-56 max-w-full" />
          <Skeleton className="h-4 w-44 max-w-full" />
          <Skeleton className="h-4 w-40 max-w-full" />
        </div>
        <Skeleton className="h-9 w-20 shrink-0" />
      </div>
    </div>
  )
}

export function PaymentAddressCard() {
  const {
    lines,
    address,
    canUpdate,
    isPending,
    error,
    refetch,
    isRefetching,
    isUpdateOpen,
    setIsUpdateOpen,
    openUpdate,
    handleSubmit,
    isUpdating,
    errorMessage,
  } = usePaymentAddressCard()

  if (isPending) {
    return (
      <>
        <p role="status" className="sr-only">
          Loading payment address...
        </p>
        <div aria-hidden="true">
          <PaymentAddressCardSkeleton />
        </div>
      </>
    )
  }

  return (
    <>
      <div className="rounded-xl border bg-card p-6">
        <h3 className="text-base font-semibold">Payment address</h3>
        {error ? (
          <div className="mt-4">
            <ErrorPill onRetry={refetch} isRetrying={isRefetching}>
              Unable to load payment address.
            </ErrorPill>
          </div>
        ) : lines.length > 0 ? (
          <div className="mt-4 flex flex-wrap items-start gap-4">
            <div className="min-w-0 flex-1 basis-48">
              <PaymentAddressDetails lines={lines} />
            </div>
            {canUpdate ? (
              <Button
                type="button"
                variant="outline"
                size="sm"
                disabled={isUpdating}
                onClick={openUpdate}
              >
                {isUpdating ? "Updating…" : "Update"}
              </Button>
            ) : null}
          </div>
        ) : (
          <div className="mt-4 flex flex-wrap items-center gap-4">
            <span className="flex size-10 shrink-0 items-center justify-center rounded-lg bg-blue-500/10 text-blue-600 dark:text-blue-400">
              <MapPin className="size-5" aria-hidden="true" />
            </span>
            <p className="min-w-0 flex-1 basis-48 text-sm text-muted-foreground">
              No payment address on file.
            </p>
          </div>
        )}
      </div>
      {isUpdateOpen && address ? (
        <PaymentAddressDialog
          open={isUpdateOpen}
          onOpenChange={setIsUpdateOpen}
          initialValues={{
            firstLine: address.firstLine,
            secondLine: address.secondLine,
            region: address.region,
            city: address.city,
            postalCode: address.postalCode,
            countryCode: address.countryCode,
          }}
          onSubmit={handleSubmit}
          isPending={isUpdating}
          errorMessage={errorMessage}
        />
      ) : null}
    </>
  )
}
