import { Github01Icon, GoogleIcon } from "@hugeicons/core-free-icons"
import { HugeiconsIcon } from "@hugeicons/react"

import { Button } from "@/components/ui/button"
import { ErrorPill } from "@/components/ui/error-pill"
import { Spinner } from "@/components/ui/spinner"
import { AUTH_COPY } from "@/features/auth/constants"

import type { SocialButtonsProps } from "./interfaces"

export function SocialButtons({ social }: SocialButtonsProps) {
  const { googlePending, githubPending, isPending, errorMessage, startGoogle, startGithub } =
    social
  const providers = [
    {
      icon: GoogleIcon,
      label: AUTH_COPY.social.google,
      isPending: googlePending,
      onClick: startGoogle,
    },
    {
      icon: Github01Icon,
      label: AUTH_COPY.social.github,
      isPending: githubPending,
      onClick: startGithub,
    },
  ]

  return (
    <div className="space-y-3">
      {providers.map((provider) => (
        <Button
          key={provider.label}
          type="button"
          variant="outline"
          size="lg"
          className="w-full justify-start"
          disabled={isPending}
          aria-busy={provider.isPending || undefined}
          onClick={provider.onClick}
        >
          <HugeiconsIcon
            icon={provider.icon}
            size={20}
            aria-hidden="true"
            className="size-5 shrink-0"
          />
          {provider.label}
          {provider.isPending ? <Spinner className="ml-auto size-5" /> : null}
        </Button>
      ))}
      {errorMessage ? <ErrorPill>{errorMessage}</ErrorPill> : null}
    </div>
  )
}
