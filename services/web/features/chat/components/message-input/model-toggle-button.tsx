import { Flame } from "lucide-react"

import { IconTile } from "@/components/ui/icon-tile"

import type { ModelToggleButtonProps } from "./interfaces"

export function ModelToggleButton({ isFlareSelected, onToggle }: ModelToggleButtonProps) {
  return (
    <button
      type="button"
      onClick={onToggle}
      aria-pressed={isFlareSelected}
      aria-label="Flare"
      className="group inline-flex items-center justify-center rounded-lg outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
    >
      <IconTile
        icon={Flame}
        tone={isFlareSelected ? "purple" : "muted"}
        size="sm"
        bordered
      >
        <span className="max-w-0 min-w-0 overflow-hidden opacity-0 transition-all delay-150 duration-300 ease-in-out group-hover:max-w-16 group-hover:opacity-100 group-hover:delay-0 group-focus-visible:max-w-16 group-focus-visible:opacity-100 group-focus-visible:delay-0 motion-reduce:transition-none">
          <span className="block pl-1.5 text-sm font-medium whitespace-nowrap">Flare</span>
        </span>
      </IconTile>
    </button>
  )
}
