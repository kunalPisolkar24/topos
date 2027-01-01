"use client"

import { Monitor, Smartphone, Tablet } from "lucide-react"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { ConfirmActionDialog } from "@/components/ui/confirm-action-dialog"
import type { SessionRowProps } from "@/features/settings/components/sessions/interfaces"
import { deviceLabel } from "@/features/settings/utils/sessions/device-label"
import { formatDateTime } from "@/features/settings/utils/format-date"
import { locationLabel } from "@/features/settings/utils/sessions/location-label"

export function SessionRow({ session, onRevoke, isRevoking, onSignOut, isSigningOut }: SessionRowProps) {
  const deviceType = session.deviceType.toLowerCase()
  const lastSeen = formatDateTime(session.lastSeenAt)
  const expires = formatDateTime(session.expiresAt)
  const location = locationLabel(session)

  return (
    <li className="flex flex-wrap items-center gap-4 p-4 max-md:flex-nowrap">
      <span
        className={`flex size-10 shrink-0 items-center justify-center rounded-lg ${
          session.current
            ? "bg-blue-500/10 text-blue-600 dark:text-blue-400"
            : "bg-secondary text-muted-foreground"
        }`}
      >
        {deviceType.includes("mobile") ? (
          <Smartphone className="size-5" aria-hidden="true" />
        ) : deviceType.includes("tablet") ? (
          <Tablet className="size-5" aria-hidden="true" />
        ) : (
          <Monitor className="size-5" aria-hidden="true" />
        )}
      </span>

      <div className="min-w-0 flex-1 basis-48 space-y-1">
        <p className="flex items-center justify-between gap-2 text-sm font-medium md:flex-wrap md:justify-start">
          <span className="min-w-0 flex-1 truncate md:flex-initial">{deviceLabel(session)}</span>
          {session.current ? <Badge variant="brandSoft">Current</Badge> : null}
        </p>
        {location ? <p className="truncate text-xs text-muted-foreground">{location}</p> : null}
        <p className="text-xs text-muted-foreground">
          <span className="block lg:inline">
            {lastSeen ? `Last seen ${lastSeen}` : "Last seen unknown"}
          </span>
          {expires ? (
            <span className="block lg:inline">
              <span aria-hidden="true" className="hidden lg:inline">
                {" · "}
              </span>
              Expires {expires}
            </span>
          ) : null}
        </p>
      </div>

      <div className="flex self-end md:self-center">
        {session.current ? (
          <ConfirmActionDialog
            trigger={
              <Button type="button" variant="outline" size="sm" disabled={isSigningOut}>
                Sign out
              </Button>
            }
            title="Sign out of this device?"
            description={`${deviceLabel(session)} will be signed out. Your other sessions will stay signed in.`}
            actionLabel="Sign out"
            pendingLabel="Signing out..."
            isPending={isSigningOut}
            onConfirm={onSignOut}
          />
        ) : (
          <ConfirmActionDialog
            trigger={
              <Button type="button" variant="outline" size="sm" disabled={isRevoking}>
                Revoke
              </Button>
            }
            title="Revoke this session?"
            description={`${deviceLabel(session)} will be signed out immediately. This cannot be undone.`}
            actionLabel="Revoke session"
            pendingLabel="Revoking..."
            isPending={isRevoking}
            onConfirm={() => onRevoke(session)}
          />
        )}
      </div>
    </li>
  )
}
