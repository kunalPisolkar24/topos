import { HugeiconsIcon } from "@hugeicons/react"
import { BadgeCheck } from "lucide-react"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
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
      <span className="flex size-10 shrink-0 items-center justify-center rounded-lg border border-purple-500/50 bg-purple-500/10 text-purple-600 dark:border-purple-400/50 dark:bg-purple-500/20 dark:text-purple-400">
        <HugeiconsIcon icon={provider.icon} size={24} aria-hidden="true" className="size-6" />
      </span>

      <div className="min-w-0 flex-1 basis-48 space-y-1">
        <p className="flex flex-wrap items-center gap-2 text-sm font-medium">
          {provider.label}
          {account ? (
            <Badge variant="success">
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
