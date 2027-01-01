import type { SettingsSectionProps } from "@/features/settings/components/layout/interfaces"

export function SettingsSection({ title, description, children }: SettingsSectionProps) {
  return (
    <section className="space-y-6">
      <div className="space-y-1">
        <h2 className="font-display text-2xl font-medium sm:text-3xl">{title}</h2>
        <p className="text-sm text-muted-foreground">{description}</p>
      </div>
      {children}
    </section>
  )
}
