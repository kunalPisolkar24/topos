export interface UseSocialAuthOptions {
  callbackUrl?: string
}

export interface UseSocialAuthReturn {
  googlePending: boolean
  githubPending: boolean
  isPending: boolean
  errorMessage: string | null
  startGoogle: () => void
  startGithub: () => void
}
