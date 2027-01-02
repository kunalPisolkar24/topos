"use client"

import { BadgeCheck, CircleAlert } from "lucide-react"

import { Badge } from "@/components/ui/badge"
import { DetailCard } from "@/components/ui/detail-card"
import { ErrorPill } from "@/components/ui/error-pill"
import { Skeleton } from "@/components/ui/skeleton"
import { useMe } from "@/features/settings/hooks/use-me"
import { formatDate } from "@/features/settings/utils/format-date"

export function AccountDetails() {
  const { data: user, isPending, error, refetch, isFetching } = useMe()

  return (
    <div className="space-y-3">
      <h3 className="font-mono text-[11px] font-medium tracking-widest text-muted-foreground uppercase">Account details</h3>
      {isPending ? (
        <>
          <p role="status" className="sr-only">
            Loading account details...
          </p>
          <div aria-hidden="true" className="grid gap-4 sm:grid-cols-2">
            <DetailCard label="Email">
              <Skeleton className="h-4 w-48 max-w-full" />
            </DetailCard>
            <DetailCard label="Member since">
              <Skeleton className="h-4 w-28 max-w-full" />
            </DetailCard>
          </div>
        </>
      ) : error || !user ? (
        <ErrorPill onRetry={refetch} isRetrying={isFetching}>
          Unable to load account details.
        </ErrorPill>
      ) : (
        <div className="grid gap-4 sm:grid-cols-2">
          <DetailCard label="Email">
            <span className="flex flex-wrap items-center gap-2">
              <span>{user.email}</span>
              {user.emailVerified ? (
                <Badge variant="secondary">
                  <BadgeCheck aria-hidden="true" />
                  Verified
                </Badge>
              ) : (
                <Badge variant="outline">
                  <CircleAlert aria-hidden="true" />
                  Not verified
                </Badge>
              )}
            </span>
          </DetailCard>
          <DetailCard label="Member since">{formatDate(user.createdAt) ?? "—"}</DetailCard>
        </div>
      )}
    </div>
  )
}
