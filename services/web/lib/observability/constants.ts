import type { AuthFailureReason, CallStatus } from "./types"

export const CALL_SUCCESS: CallStatus = "success"
export const CALL_ERROR: CallStatus = "error"

export const AUTH_FAILURE_TURNSTILE_REJECTED: AuthFailureReason = "turnstile_rejected"
export const AUTH_FAILURE_TURNSTILE_UNAVAILABLE: AuthFailureReason = "turnstile_unavailable"
export const AUTH_FAILURE_SERVICE_UNAVAILABLE: AuthFailureReason = "service_unavailable"
