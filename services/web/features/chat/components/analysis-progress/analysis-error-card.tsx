import { memo } from "react"

import Link from "next/link"

import { CircleFadingArrowUp, RotateCcw } from "lucide-react"

import { Button } from "@/components/ui/button"
import { GlassPanel } from "@/components/ui/glass-panel"
import { IconTile } from "@/components/ui/icon-tile"

import { UPGRADE_ROUTE } from "@/features/chat/constants"
import { PanelHairline } from "@/features/chat/components/panel-hairline"

import { ANALYSIS_ERROR_FALLBACK_MESSAGE, ERROR_CARD_CONFIG } from "./constants"
import type { AnalysisErrorCardProps } from "./interfaces"

export const AnalysisErrorCard = memo(function AnalysisErrorCard({
  status,
  error,
  errorKind,
  onRetry,
  isRetryDisabled = false,
}: AnalysisErrorCardProps) {
  const config = ERROR_CARD_CONFIG[status]
  const isUsageLimit = errorKind === "usage_limit_exceeded"

  return (
    <div className="flex w-4/5 flex-col items-start gap-4 max-lg:ml-5">
      <GlassPanel
        elevated
        tinted
        panel
        role="alert"
        className="relative w-full max-w-sm overflow-hidden"
      >
        <PanelHairline />
        <div className="flex flex-col gap-3 px-4 py-4 sm:px-5">
          <div className="flex items-center gap-3">
            <IconTile icon={config.icon} tone="muted" size="sm" bordered />
            <span className="font-display text-lg leading-none font-medium tracking-wide uppercase">
              {config.title}
            </span>
          </div>
          <p className="text-sm text-muted-foreground">
            {error ?? ANALYSIS_ERROR_FALLBACK_MESSAGE}
          </p>
          {isUsageLimit ? (
            <Button asChild variant="glass" size="sm" className="w-fit">
              <Link href={UPGRADE_ROUTE}>
                <CircleFadingArrowUp size={14} aria-hidden="true" />
                Upgrade Plan
              </Link>
            </Button>
          ) : (
            onRetry && (
              <Button
                type="button"
                variant="glass"
                size="sm"
                disabled={isRetryDisabled}
                onClick={onRetry}
                className="w-fit"
              >
                <RotateCcw size={14} aria-hidden="true" />
                Retry
              </Button>
            )
          )}
        </div>
      </GlassPanel>
    </div>
  )
})
