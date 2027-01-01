export interface UseTurnstileReturn {
  token: string | null
  key: number
  siteKey: string
  isConfigured: boolean
  errorCode: string | null
  errorMessage: string | null
  onVerify: (token: string) => void
  onError: (error: string) => void
  onExpire: () => void
  onTimeout: () => void
  reset: () => void
}
