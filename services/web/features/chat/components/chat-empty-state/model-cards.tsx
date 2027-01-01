import { GlassPanel } from "@/components/ui/glass-panel"
import { IconTile } from "@/components/ui/icon-tile"

import { PanelHairline } from "@/features/chat/components/panel-hairline"

import { MODELS } from "./constants"

export function ModelCards() {
  return (
    <ul className="grid w-full grid-cols-1 gap-3 sm:grid-cols-2">
      {MODELS.map((model) => (
        <li key={model.name}>
          <GlassPanel tinted className="relative h-full overflow-hidden">
            <PanelHairline />
            <div className="flex items-center gap-3 px-4 py-3 text-left">
              <IconTile icon={model.icon} tone={model.tone} size="sm" bordered />
              <span className="flex min-w-0 flex-col">
                <span className="font-display text-lg font-medium uppercase leading-none tracking-wide text-foreground">
                  {model.name}
                </span>
                <span className="mt-1 whitespace-nowrap text-xs leading-none text-muted-foreground">
                  {model.description}
                </span>
              </span>
            </div>
          </GlassPanel>
        </li>
      ))}
    </ul>
  )
}
