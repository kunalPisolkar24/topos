"use client"

import { m } from "framer-motion"
import { Infinity as InfinityIcon } from "lucide-react"

import type { UsageStatsProps } from "@/features/settings/components/billing/subscription/interfaces"

export function UsageStats({ usage }: UsageStatsProps) {
  const dailyPercentage =
    !usage.premium && usage.dailyLimit > 0
      ? Math.min((usage.dailyCount / usage.dailyLimit) * 100, 100)
      : 0
  const nearLimit = dailyPercentage > 90

  return (
    <div className="space-y-5">
      <div className="space-y-2">
        <div className="flex items-baseline justify-between gap-3">
          <p className="text-sm font-medium text-muted-foreground">Daily usage</p>
          {usage.premium ? (
            <span className="flex items-center gap-1.5 text-sm font-medium tabular-nums">
              {usage.dailyCount.toLocaleString()}
              <span className="text-muted-foreground">/</span>
              <InfinityIcon className="size-4 text-purple-500" aria-hidden="true" />
            </span>
          ) : (
            <p className="text-sm font-medium tabular-nums">
              {usage.dailyCount.toLocaleString()}
              <span className="text-muted-foreground"> / {usage.dailyLimit.toLocaleString()}</span>
            </p>
          )}
        </div>

        {!usage.premium ? (
          <>
            <div
              className="h-2 w-full overflow-hidden rounded-full bg-secondary"
              role="progressbar"
              aria-valuemin={0}
              aria-valuemax={usage.dailyLimit}
              aria-valuenow={usage.dailyCount}
              aria-label="Daily usage"
            >
              <m.div
                className={nearLimit ? "h-full bg-destructive" : "h-full bg-blue-600"}
                initial={{ width: "0%" }}
                animate={{ width: `${dailyPercentage}%` }}
                transition={{ duration: 0.6, ease: "easeOut" }}
              />
            </div>
            <p className="text-xs text-muted-foreground">
              {usage.remaining.toLocaleString()} remaining today
            </p>
          </>
        ) : null}
      </div>

      <div className="rounded-lg bg-secondary/50 p-4">
        <p className="text-[11px] font-bold tracking-widest text-muted-foreground uppercase">
          Lifetime scans
        </p>
        <p className="mt-1 font-display text-3xl leading-none font-medium tabular-nums">
          {usage.totalCount.toLocaleString()}
        </p>
      </div>
    </div>
  )
}
