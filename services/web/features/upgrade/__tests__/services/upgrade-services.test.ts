import { QueryClient } from "@tanstack/react-query"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"

import { pollUntilEntitled } from "@/features/upgrade/services/activation-polling"
import { activateCheckout } from "@/features/upgrade/services/checkout-activation"
import type { Subscription } from "@/lib/users/types"

const paddleMocks = vi.hoisted(() => {
  const open = vi.fn()
  const state: { eventCallback: ((event: { name: string }) => void) | null } = { eventCallback: null }
  const initializePaddle = vi.fn(async (options: { eventCallback: (event: { name: string }) => void }) => {
    state.eventCallback = options.eventCallback
    return { Checkout: { open } }
  })
  return {
    open,
    initializePaddle,
    state,
    publicEnv: {
      paddle: { isConfigured: true, clientToken: "tok", environment: "sandbox" as const },
    },
  }
})

vi.mock("@paddle/paddle-js", () => ({
  CheckoutEventNames: {
    CHECKOUT_COMPLETED: "checkout.completed",
    CHECKOUT_CLOSED: "checkout.closed",
  },
  initializePaddle: paddleMocks.initializePaddle,
}))

vi.mock("@/lib/config/public-env", () => ({ publicEnv: paddleMocks.publicEnv }))

const { initPaddle, openPaddleCheckout, openPaddleTransactionCheckout, registerCheckoutHandlers, registerTransactionCheckoutHandlers } =
  await import("@/features/upgrade/services/paddle")

function entitledSubscription(): Subscription {
  return {
    id: "sub-1",
    status: "active",
    priceId: "price-1",
    customerId: "cus-1",
    environment: "production",
    currencyCode: "USD",
    currentPeriodStart: null,
    currentPeriodEnd: "2999-01-01T00:00:00.000Z",
    nextBilledAt: null,
    scheduledAction: null,
    scheduledEffectiveAt: null,
    scheduledResumeAt: null,
    cancelRequestedAt: null,
    canceledAt: null,
    pausedAt: null,
    startedAt: null,
    address: null,
  }
}

describe("pollUntilEntitled", () => {
  beforeEach(() => vi.useFakeTimers())
  afterEach(() => vi.useRealTimers())

  it("returns true on the first successful check", async () => {
    const check = vi.fn(async () => true)
    await expect(pollUntilEntitled(check, { intervalMs: 100, timeoutMs: 1000 })).resolves.toBe(true)
    expect(check).toHaveBeenCalledTimes(1)
  })

  it("polls until entitled, tolerating check failures", async () => {
    const check = vi.fn()
      .mockRejectedValueOnce(new Error("down"))
      .mockResolvedValueOnce(false)
      .mockResolvedValueOnce(true)
    const promise = pollUntilEntitled(check, { intervalMs: 100, timeoutMs: 1000 })
    await vi.advanceTimersByTimeAsync(200)
    await expect(promise).resolves.toBe(true)
    expect(check).toHaveBeenCalledTimes(3)
  })

  it("returns false when the deadline arrives", async () => {
    const check = vi.fn(async () => false)
    const promise = pollUntilEntitled(check, { intervalMs: 100, timeoutMs: 250 })
    await vi.advanceTimersByTimeAsync(1000)
    await expect(promise).resolves.toBe(false)
    expect(check.mock.calls.length).toBeGreaterThanOrEqual(2)
  })

  it("uses defaults when no options are given", async () => {
    const check = vi.fn(async () => true)
    await expect(pollUntilEntitled(check)).resolves.toBe(true)
  })
})

describe("activateCheckout", () => {
  beforeEach(() => vi.useFakeTimers())
  afterEach(() => vi.useRealTimers())

  it("polls the subscription, invalidates caches and calls onActivated", async () => {
    const queryClient = new QueryClient()
    const invalidate = vi.spyOn(queryClient, "invalidateQueries").mockResolvedValue(undefined)
    const onActivated = vi.fn()
    const refetchSubscription = vi.fn()
      .mockResolvedValueOnce({ data: null })
      .mockResolvedValueOnce({ data: entitledSubscription() })
    const promise = activateCheckout({ queryClient, refetchSubscription, onActivated })
    await vi.advanceTimersByTimeAsync(2000)
    await promise
    expect(invalidate).toHaveBeenCalledWith({ queryKey: ["usage"] })
    expect(invalidate).toHaveBeenCalledWith({ queryKey: ["subscription"] })
    expect(onActivated).toHaveBeenCalledTimes(1)
  })

  it("throws activation-timeout when entitlement never lands", async () => {
    const queryClient = new QueryClient()
    const refetchSubscription = vi.fn(async () => ({ data: null }))
    const onActivated = vi.fn()
    const promise = activateCheckout({ queryClient, refetchSubscription, onActivated })
    const assertion = expect(promise).rejects.toThrow("activation-timeout")
    await vi.advanceTimersByTimeAsync(61_000)
    await assertion
    expect(onActivated).not.toHaveBeenCalled()
  })
})

describe("paddle service", () => {
  beforeEach(() => {
    paddleMocks.initializePaddle.mockClear()
    paddleMocks.open.mockClear()
    paddleMocks.publicEnv.paddle.isConfigured = true
    registerCheckoutHandlers({ onCompleted: vi.fn(), onClosed: vi.fn() })
    registerTransactionCheckoutHandlers(null)
  })

  function capturedEventCallback() {
    if (!paddleMocks.state.eventCallback) throw new Error("Paddle was never initialized")
    return paddleMocks.state.eventCallback
  }

  it("returns undefined without initializing when unconfigured", async () => {
    paddleMocks.publicEnv.paddle.isConfigured = false
    await expect(initPaddle()).resolves.toBeUndefined()
    expect(paddleMocks.initializePaddle).not.toHaveBeenCalled()
    expect(await openPaddleCheckout({ priceId: "p", email: "a@b.com", userId: "u", theme: "dark" })).toBe(false)
    expect(await openPaddleTransactionCheckout({ transactionId: "t", theme: "light" })).toBe(false)
  })

  it("initializes once and opens subscription checkout with the right payload", async () => {
    await expect(initPaddle()).resolves.toBeDefined()
    await expect(
      openPaddleCheckout({ priceId: "price-1", email: "a@b.com", userId: "u1", theme: "dark" }),
    ).resolves.toBe(true)
    expect(paddleMocks.open).toHaveBeenCalledWith({
      items: [{ priceId: "price-1", quantity: 1 }],
      customer: { email: "a@b.com" },
      customData: { user_id: "u1" },
      settings: { displayMode: "overlay", theme: "dark" },
    })
    await openPaddleCheckout({ priceId: "price-2", email: "a@b.com", userId: "u1", theme: "light" })
    expect(paddleMocks.initializePaddle).toHaveBeenCalledTimes(1)
  })

  it("opens transaction checkout with the transaction id", async () => {
    await expect(openPaddleTransactionCheckout({ transactionId: "tx-1", theme: "light" })).resolves.toBe(true)
    expect(paddleMocks.open).toHaveBeenCalledWith({
      transactionId: "tx-1",
      settings: { displayMode: "overlay", theme: "light" },
    })
  })

  it("routes completed/closed events to the registered handlers, transaction first", async () => {
    await initPaddle()
    const callback = capturedEventCallback()
    const handlers = { onCompleted: vi.fn(), onClosed: vi.fn() }
    const txHandlers = { onCompleted: vi.fn(), onClosed: vi.fn() }
    registerCheckoutHandlers(handlers)

    callback({ name: "checkout.completed" })
    expect(handlers.onCompleted).toHaveBeenCalledTimes(1)

    registerTransactionCheckoutHandlers(txHandlers)
    callback({ name: "checkout.completed" })
    callback({ name: "checkout.closed" })
    expect(txHandlers.onCompleted).toHaveBeenCalledTimes(1)
    expect(txHandlers.onClosed).toHaveBeenCalledTimes(1)
    expect(handlers.onCompleted).toHaveBeenCalledTimes(1)

    registerTransactionCheckoutHandlers(null)
    callback({ name: "checkout.closed" })
    expect(handlers.onClosed).toHaveBeenCalledTimes(1)

    callback({ name: "checkout.loaded" })
    expect(handlers.onCompleted).toHaveBeenCalledTimes(1)
  })

  it("tolerates events with no handlers registered", async () => {
    await initPaddle()
    registerCheckoutHandlers({ onCompleted: vi.fn(), onClosed: vi.fn() })
    registerTransactionCheckoutHandlers(null)
    expect(() => capturedEventCallback()({ name: "checkout.completed" })).not.toThrow()
  })
})
