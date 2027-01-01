"use client"

import { cn } from "cn"

import { SECTIONS } from "@/features/settings/components/layout/constants"
import type { SettingsNavProps } from "@/features/settings/components/layout/interfaces"

export function SettingsNav({
  active,
  onChange,
  orientation = "vertical",
  className,
}: SettingsNavProps) {
  const horizontal = orientation === "horizontal"

  return (
    <nav
      aria-label="Settings"
      className={cn(
        horizontal ? "scrollbar-none flex gap-2 overflow-x-auto pb-1" : "flex flex-col gap-1",
        className,
      )}
    >
      {SECTIONS.map((section) => {
        const Icon = section.icon
        const isActive = active === section.id
        return (
          <button
            key={section.id}
            type="button"
            aria-current={isActive ? "page" : undefined}
            onClick={() => onChange(section.id)}
            className={cn(
              "flex shrink-0 items-center gap-3 text-sm font-medium whitespace-nowrap transition-colors",
              horizontal ? "rounded-full px-4 py-2" : "rounded-lg px-4 py-2.5",
              isActive
                ? "bg-secondary text-foreground shadow-sm"
                : "text-muted-foreground hover:bg-secondary/50 hover:text-foreground",
            )}
          >
            <Icon className="size-4" aria-hidden="true" />
            {section.label}
          </button>
        )
      })}
    </nav>
  )
}
