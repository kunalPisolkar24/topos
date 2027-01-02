"use client"

import { Panel } from "@/components/layout/panel"
import { AUTH_COPY } from "@/features/auth/constants"
import { useSocialAuth } from "@/features/auth/hooks/auth-card/use-social-auth"

import { AuthFooter } from "./auth-footer"
import { AuthHeader } from "./auth-header"
import type { AuthCardProps } from "./interfaces"
import { SocialButtons } from "./social-buttons"

export function AuthCard({
  label,
  title,
  backHref,
  backLabel,
  children,
  callbackUrl,
}: AuthCardProps) {
  const social = useSocialAuth({ callbackUrl })

  return (
    <Panel className="w-full">
      <div className="space-y-6 p-6">
        <AuthHeader label={label} title={title} />
        <div className="space-y-4">
          <SocialButtons social={social} />
          <div className="flex items-center gap-3">
            <span className="h-px flex-1 bg-outline-variant/20" />
            <span className="font-mono text-[11px] font-medium uppercase tracking-widest text-muted-foreground">
              {AUTH_COPY.social.divider}
            </span>
            <span className="h-px flex-1 bg-outline-variant/20" />
          </div>
        </div>
        {children}
      </div>
      <AuthFooter label={backLabel} href={backHref} />
    </Panel>
  )
}
