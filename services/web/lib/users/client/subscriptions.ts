import {
  PAYMENT_PROCEDURES,
  SUBSCRIPTION_EFFECTIVE_FROM,
  SUBSCRIPTION_ON_RESUME,
} from "../constants"
import type {
  CancelSubscriptionInput,
  PauseSubscriptionInput,
  ResumeSubscriptionInput,
  UpdatePaymentAddressInput,
} from "../interfaces"
import { UsersServiceError } from "../errors"
import type { Subscription, SubscriptionResponse } from "../types"
import { toSubscription } from "../utils/to-subscription"
import { call } from "./transport"

export async function getSubscription(sessionId: string): Promise<Subscription | null> {
  const response = await call<{ subscription?: SubscriptionResponse }>(
    `${PAYMENT_PROCEDURES}/GetSubscription`,
    {},
    { "X-Session-Id": sessionId },
  )

  return response.subscription ? toSubscription(response.subscription) : null
}

export async function updatePaymentAddress(
  sessionId: string,
  input: UpdatePaymentAddressInput,
): Promise<Subscription> {
  const response = await call<{ subscription?: SubscriptionResponse }>(
    `${PAYMENT_PROCEDURES}/UpdatePaymentAddress`,
    {
      firstLine: input.firstLine,
      secondLine: input.secondLine,
      region: input.region,
      city: input.city,
      postalCode: input.postalCode,
      countryCode: input.countryCode,
    },
    { "X-Session-Id": sessionId },
  )

  if (!response.subscription) {
    throw new UsersServiceError("unavailable", "Unable to update payment address")
  }
  return toSubscription(response.subscription)
}

function subscriptionFromResponse(response: { subscription?: SubscriptionResponse }): Subscription {
  if (!response.subscription) {
    throw new UsersServiceError("unavailable", "Unable to update subscription")
  }
  return toSubscription(response.subscription)
}

export async function cancelSubscription(
  sessionId: string,
  input: CancelSubscriptionInput,
): Promise<Subscription> {
  const response = await call<{ subscription?: SubscriptionResponse }>(
    `${PAYMENT_PROCEDURES}/CancelSubscription`,
    { effectiveFrom: SUBSCRIPTION_EFFECTIVE_FROM[input.effectiveFrom] },
    { "X-Session-Id": sessionId },
  )
  return subscriptionFromResponse(response)
}

export async function pauseSubscription(
  sessionId: string,
  input: PauseSubscriptionInput,
): Promise<Subscription> {
  const response = await call<{ subscription?: SubscriptionResponse }>(
    `${PAYMENT_PROCEDURES}/PauseSubscription`,
    {
      effectiveFrom: SUBSCRIPTION_EFFECTIVE_FROM[input.effectiveFrom],
      resumeAt: input.resumeAt ?? undefined,
      onResume: SUBSCRIPTION_ON_RESUME[input.onResume ?? "start_new_billing_period"],
    },
    { "X-Session-Id": sessionId },
  )
  return subscriptionFromResponse(response)
}

export async function resumeSubscription(
  sessionId: string,
  input: ResumeSubscriptionInput,
): Promise<Subscription> {
  const onResume = SUBSCRIPTION_ON_RESUME[input.onResume ?? "start_new_billing_period"]
  const response = await call<{ subscription?: SubscriptionResponse }>(
    `${PAYMENT_PROCEDURES}/ResumeSubscription`,
    input.immediately ? { immediately: {}, onResume } : { at: input.at, onResume },
    { "X-Session-Id": sessionId },
  )
  return subscriptionFromResponse(response)
}

export async function removeScheduledChange(sessionId: string): Promise<Subscription> {
  const response = await call<{ subscription?: SubscriptionResponse }>(
    `${PAYMENT_PROCEDURES}/RemoveScheduledChange`,
    {},
    { "X-Session-Id": sessionId },
  )
  return subscriptionFromResponse(response)
}
