"use client"

import { useCallback, useState } from "react"
import { signIn } from "next-auth/react"

import { authErrorMessage } from "@/features/auth/errors"
import type {
  UseSocialAuthOptions,
  UseSocialAuthReturn,
} from "@/features/auth/hooks/auth-card/interfaces"
import type { OAuthProvider } from "@/lib/users/types"

export function useSocialAuth({ callbackUrl }: UseSocialAuthOptions): UseSocialAuthReturn {
  const [pendingProvider, setPendingProvider] = useState<OAuthProvider | null>(null)
  const [errorMessage, setErrorMessage] = useState<string | null>(null)

  const start = useCallback(
    (provider: OAuthProvider) => {
      setPendingProvider(provider)
      setErrorMessage(null)
      void signIn(provider, { callbackUrl: callbackUrl ?? "/chat" })
        .catch(() => setErrorMessage(authErrorMessage("service_unavailable")))
        .finally(() => setPendingProvider(null))
    },
    [callbackUrl],
  )

  const startGoogle = useCallback(() => start("google"), [start])
  const startGithub = useCallback(() => start("github"), [start])

  return {
    googlePending: pendingProvider === "google",
    githubPending: pendingProvider === "github",
    isPending: pendingProvider !== null,
    errorMessage,
    startGoogle,
    startGithub,
  }
}
