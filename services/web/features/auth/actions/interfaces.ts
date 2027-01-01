export interface SiteverifyResponse {
  success: boolean
  "error-codes"?: string[]
}

export interface VerifyTurnstileResult {
  verified: boolean
}
