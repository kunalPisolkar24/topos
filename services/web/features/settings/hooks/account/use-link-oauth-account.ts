"use client"

import { useState } from "react"

import type { UseLinkOAuthAccountReturn } from "@/features/settings/hooks/account/interfaces"
import type { OAuthProvider } from "@/lib/users/types"

export function useLinkOAuthAccount(): UseLinkOAuthAccountReturn {
  const [connectingProvider, setConnectingProvider] = useState<OAuthProvider | null>(null)

  return {
    // Linking is a full-page OAuth redirect, not a fetch: navigation
    // leaves this page and returns to Settings when done.
    connectingProvider,
    link: (provider: OAuthProvider) => {
      setConnectingProvider(provider)
      // Full navigation is required: the target redirects out to the provider.
      const linkUrl = new URL("/api/linked-accounts/link", window.location.origin)
      linkUrl.searchParams.set("provider", provider)
      window.location.assign(linkUrl)
    },
  }
}
