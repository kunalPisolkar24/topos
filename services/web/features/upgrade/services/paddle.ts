import { CheckoutEventNames, initializePaddle, type Paddle } from "@paddle/paddle-js"

import type {
  CheckoutHandlers,
  OpenCheckoutInput,
  OpenTransactionCheckoutInput,
} from "@/features/upgrade/services/interfaces"
import { publicEnv } from "@/lib/config/public-env"

let paddlePromise: Promise<Paddle | undefined> | null = null
let handlers: CheckoutHandlers | null = null
let transactionHandlers: CheckoutHandlers | null = null

export function registerCheckoutHandlers(next: CheckoutHandlers) {
  handlers = next
}

export function registerTransactionCheckoutHandlers(next: CheckoutHandlers | null) {
  transactionHandlers = next
}

export function initPaddle(): Promise<Paddle | undefined> {
  if (!publicEnv.paddle.isConfigured) return Promise.resolve(undefined)

  paddlePromise ??= initializePaddle({
    token: publicEnv.paddle.clientToken,
    environment: publicEnv.paddle.environment,
    eventCallback: (event) => {
      if (event.name === CheckoutEventNames.CHECKOUT_COMPLETED) {
        if (transactionHandlers) transactionHandlers.onCompleted()
        else handlers?.onCompleted()
      } else if (event.name === CheckoutEventNames.CHECKOUT_CLOSED) {
        if (transactionHandlers) transactionHandlers.onClosed()
        else handlers?.onClosed()
      }
    },
  })

  return paddlePromise
}

export async function openPaddleTransactionCheckout(
  input: OpenTransactionCheckoutInput,
): Promise<boolean> {
  const paddle = await initPaddle()
  if (!paddle) return false

  paddle.Checkout.open({
    transactionId: input.transactionId,
    settings: { displayMode: "overlay", theme: input.theme },
  })

  return true
}

export async function openPaddleCheckout(input: OpenCheckoutInput): Promise<boolean> {
  const paddle = await initPaddle()
  if (!paddle) return false

  paddle.Checkout.open({
    items: [{ priceId: input.priceId, quantity: 1 }],
    customer: { email: input.email },
    customData: { user_id: input.userId },
    settings: { displayMode: "overlay", theme: input.theme },
  })

  return true
}
