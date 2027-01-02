import { BadgeCheck } from "lucide-react"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { IconTile } from "@/components/ui/icon-tile"
import { Spinner } from "@/components/ui/spinner"
import type { LinkedAccountRowProps } from "@/features/settings/components/account/interfaces"
import { formatDate, formatShortDate } from "@/features/settings/utils/format-date"

export function LinkedAccountRow({
  provider,
  account,
  isConnecting,
  isAnyConnecting,
  onConnect,
}: LinkedAccountRowProps) {
  const connectedOn = account ? formatDate(account.connectedAt) : null
  const connectedOnShort = account ? formatShortDate(account.connectedAt) : null

  return (
    <li className="flex flex-wrap items-center gap-4 p-4">
      <IconTile hugeIcon={provider.icon} tone="purple" bordered />

      <div className="min-w-0 flex-1 basis-48 space-y-1">
        <p className="flex flex-wrap items-center gap-2 text-sm font-medium">
          {provider.label}
          {account ? (
            <Badge variant="secondary">
              <BadgeCheck aria-hidden="true" />
              Connected
            </Badge>
          ) : null}
        </p>
        {account ? (
          connectedOn ? (
            <p className="truncate text-xs text-muted-foreground">
              Connected{" "}
              <span className="hidden md:inline">{connectedOn}</span>
              <span className="md:hidden">{connectedOnShort}</span>
            </p>
          ) : null
        ) : (
          <p className="text-xs text-muted-foreground">Not connected.</p>
        )}
      </div>

      {!account ? (
        <Button
          type="button"
          variant="outline"
          size="sm"
          disabled={isAnyConnecting}
          onClick={() => onConnect(provider.id)}
        >
          {isConnecting ? "Connecting..." : "Connect"}
          {isConnecting ? <Spinner /> : null}
        </Button>
      ) : null}
    </li>
  )
}
