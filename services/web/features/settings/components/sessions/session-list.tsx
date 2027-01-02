"use client"

import { ErrorPill } from "@/components/ui/error-pill"
import { Skeleton } from "@/components/ui/skeleton"
import { SessionRow } from "@/features/settings/components/sessions/session-row"
import { useSessionList } from "@/features/settings/hooks/sessions/use-session-list"

export function SessionList() {
  const {
    sessions,
    isPending,
    error,
    refetch,
    isRefetching,
    revoke,
    revokingId,
    revokeError,
    signOutCurrent,
    isSigningOut,
    logoutErrorMessage,
  } = useSessionList()

  if (isPending) {
    return (
      <>
        <p role="status" className="sr-only">
          Loading sessions...
        </p>
        <ul
          aria-hidden="true"
          className="scrollbar-none max-h-72 divide-y overflow-y-auto overscroll-contain bg-surface-lowest ring-1 ring-outline-variant/20"
        >
          {[1, 2, 3].map((row) => (
            <li key={row} className="flex flex-wrap items-center gap-4 p-4 max-md:flex-nowrap">
              <Skeleton className="size-10 shrink-0" />
              <div className="min-w-0 flex-1 basis-48 space-y-2">
                <Skeleton className="h-4 w-44 max-w-full" />
                <Skeleton className="h-3 w-32 max-w-full" />
                <Skeleton className="h-3 w-56 max-w-full" />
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
        Unable to load sessions.
      </ErrorPill>
    )
  }

  return (
    <div className="space-y-3">
      {sessions.length === 0 ? (
        <p className="text-sm text-muted-foreground">No active sessions found.</p>
      ) : (
        <ul className="scrollbar-none max-h-72 divide-y overflow-y-auto overscroll-contain bg-surface-lowest ring-1 ring-outline-variant/20">
          {sessions.map((session) => (
            <SessionRow
              key={session.id}
              session={session}
              onRevoke={revoke}
              isRevoking={revokingId === session.id}
              onSignOut={signOutCurrent}
              isSigningOut={isSigningOut}
            />
          ))}
        </ul>
      )}
      {revokeError ? (
        <ErrorPill className="mx-0">Unable to revoke that session. Please try again.</ErrorPill>
      ) : null}
      {logoutErrorMessage ? <ErrorPill className="mx-0">{logoutErrorMessage}</ErrorPill> : null}
    </div>
  )
}
