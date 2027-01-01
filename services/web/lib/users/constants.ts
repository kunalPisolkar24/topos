export const AUTH_PROCEDURES = "/users.v1.AuthService"
export const USER_PROCEDURES = "/users.v1.UserService"
export const PAYMENT_PROCEDURES = "/users.v1.PaymentService"
export const INFERENCE_PROCEDURES = "/users.v1.InferenceService"
export const CHATS_PROCEDURES = "/users.v1.ChatService"

export const SUBSCRIPTION_EFFECTIVE_FROM = {
  immediately: "SUBSCRIPTION_EFFECTIVE_FROM_IMMEDIATELY",
  next_billing_period: "SUBSCRIPTION_EFFECTIVE_FROM_NEXT_BILLING_PERIOD",
} as const

export const SUBSCRIPTION_ON_RESUME = {
  start_new_billing_period: "ON_RESUME_START_NEW_BILLING_PERIOD",
  continue_existing_billing_period: "ON_RESUME_CONTINUE_EXISTING_BILLING_PERIOD",
} as const

export const LINK_INTENT_COOKIE = "detectai-oauth-link"
export const LINK_INTENT_MAX_AGE_SECONDS = 600
