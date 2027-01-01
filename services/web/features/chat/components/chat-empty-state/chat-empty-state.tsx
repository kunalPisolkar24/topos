import { EMPTY_STATE_SUBTITLE } from "./constants"
import { FeatureHighlights } from "./feature-highlights"
import { ModelCards } from "./model-cards"
import { Reveal } from "./reveal"

export function ChatEmptyState() {
  return (
    <div className="flex min-h-0 flex-1 items-center justify-center px-4 py-10 sm:px-6">
      <div className="flex w-full max-w-xl flex-col items-center text-center">
        <Reveal>
          <FeatureHighlights />
        </Reveal>
        <Reveal delay={0.12} className="mt-6 flex w-full justify-center">
          <ModelCards />
        </Reveal>
        <Reveal delay={0.24} className="mt-6">
          <p className="max-w-md font-editorial text-sm leading-relaxed text-foreground sm:text-base">
            {EMPTY_STATE_SUBTITLE}
          </p>
        </Reveal>
      </div>
    </div>
  )
}
