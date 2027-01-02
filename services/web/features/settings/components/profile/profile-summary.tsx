import { BadgeCheck, Calendar, CircleAlert } from "lucide-react"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import type { ProfileSummaryProps } from "@/features/settings/components/profile/interfaces"
import { formatDate } from "@/features/settings/utils/format-date"

export function ProfileSummary({ user, onEdit }: ProfileSummaryProps) {
  const memberSince = formatDate(user.createdAt)

  return (
    <>
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div className="min-w-0 space-y-1">
          <h3 className="truncate text-xl font-semibold">{user.name}</h3>
          <p className="flex flex-wrap items-center gap-2 text-sm text-muted-foreground">
            <span className="truncate">{user.email}</span>
            {user.emailVerified ? (
              <Badge variant="secondary">
                <BadgeCheck aria-hidden="true" />
                Email verified
              </Badge>
            ) : (
              <Badge variant="outline">
                <CircleAlert aria-hidden="true" />
                Email not verified
              </Badge>
            )}
          </p>
        </div>
        <Button type="button" variant="outline" size="sm" onClick={onEdit}>
          Edit profile
        </Button>
      </div>

      {memberSince ? (
        <div className="flex flex-wrap items-center gap-2">
          <span className="flex items-center gap-1.5 text-xs text-muted-foreground">
            <Calendar className="size-4" aria-hidden="true" />
            Member since {memberSince}
          </span>
        </div>
      ) : null}
    </>
  )
}
