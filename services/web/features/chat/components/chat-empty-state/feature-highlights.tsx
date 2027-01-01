import { FEATURES } from "./constants"

export function FeatureHighlights() {
  return (
    <ul className="flex flex-wrap items-center justify-center gap-x-5 gap-y-2 text-sm text-muted-foreground">
      {FEATURES.map((feature) => (
        <li key={feature.label} className="flex items-center gap-1.5">
          <feature.icon
            className={`size-4 shrink-0 ${feature.iconClassName}`}
            aria-hidden="true"
          />
          {feature.label}
        </li>
      ))}
    </ul>
  )
}
