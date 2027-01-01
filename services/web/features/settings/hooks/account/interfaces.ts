import type { LinkedAccount, OAuthProvider } from "@/lib/users/types"

export interface LinkedAccountsResponse {
  accounts: LinkedAccount[]
}

export interface UseLinkOAuthAccountReturn {
  connectingProvider: OAuthProvider | null
  link: (provider: OAuthProvider) => void
}

export interface UseLinkedAccountsReturn {
  accounts: LinkedAccount[]
  isPending: boolean
  error: Error | null
  refetch: () => void
  isRefetching: boolean
  connectingProvider: OAuthProvider | null
  link: (provider: OAuthProvider) => void
}

export interface UseAccountSectionReturn {
  linkError: string | null
  onSignOutAll: () => void
  isSigningOutAll: boolean
  signOutAllErrorMessage: string | null
}
