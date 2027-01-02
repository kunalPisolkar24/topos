"use client"

import { ErrorPill } from "@/components/ui/error-pill"
import { Skeleton } from "@/components/ui/skeleton"
import { PROVIDERS } from "@/features/settings/components/account/constants"
import { LinkedAccountRow } from "@/features/settings/components/account/linked-account-row"
import { useLinkedAccounts } from "@/features/settings/hooks/account/use-linked-accounts"

export function LinkedAccounts() {
  const { accounts, isPending, error, refetch, isRefetching, connectingProvider, link } =
    useLinkedAccounts()

  if (isPending) {
    return (
      <>
        <p role="status" className="sr-only">
          Loading linked accounts...
        </p>
        <ul aria-hidden="true" className="divide-y bg-surface-lowest ring-1 ring-outline-variant/20">
          {PROVIDERS.map((provider) => (
            <li key={provider.id} className="flex flex-wrap items-center gap-4 p-4">
              <Skeleton className="size-10 shrink-0" />
              <div className="min-w-0 flex-1 basis-48 space-y-2">
                <Skeleton className="h-4 w-32 max-w-full" />
                <Skeleton className="h-3 w-44 max-w-full" />
              </div>
              <Skeleton className="h-9 w-20" />
            </li>
          ))}
        </ul>
      </>
    )
  }

  if (error) {
    return (
      <ErrorPill onRetry={refetch} isRetrying={isRefetching}>
        Unable to load linked accounts.
      </ErrorPill>
    )
  }

  return (
    <div className="space-y-3">
      <ul className="divide-y bg-surface-lowest ring-1 ring-outline-variant/20">
        {PROVIDERS.map((provider) => (
          <LinkedAccountRow
            key={provider.id}
            provider={provider}
            account={accounts.find((account) => account.provider === provider.id)}
            isConnecting={connectingProvider === provider.id}
            isAnyConnecting={connectingProvider !== null}
            onConnect={link}
          />
        ))}
      </ul>
      <p className="text-xs text-muted-foreground">
        The provider account email must match your account email.
      </p>
    </div>
  )
}
