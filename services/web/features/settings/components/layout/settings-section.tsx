import type { SettingsSectionProps } from "@/features/settings/components/layout/interfaces"

export function SettingsSection({ title, description, children }: SettingsSectionProps) {
  return (
    <section className="space-y-6">
      <div className="space-y-1">
        <h2 className="text-xl font-semibold tracking-tight text-foreground sm:text-2xl">{title}</h2>
        <p className="text-sm text-muted-foreground">{description}</p>
      </div>
      {children}
    </section>
  )
}
