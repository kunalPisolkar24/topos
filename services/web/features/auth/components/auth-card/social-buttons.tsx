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
      <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
        {providers.map((provider) => (
          <Button
            key={provider.label}
            type="button"
            variant="outline"
            size="lg"
            className="w-full"
            disabled={isPending}
            onClick={provider.onClick}
          >
            <HugeiconsIcon
              icon={provider.icon}
              size={24}
              aria-hidden="true"
              className="size-6"
            />
            {provider.isPending ? AUTH_COPY.login.submitting : provider.label}
            {provider.isPending ? <Spinner className="size-5" /> : null}
          </Button>
        ))}
      </div>
      {errorMessage ? <ErrorPill>{errorMessage}</ErrorPill> : null}
    </div>
  )
}
