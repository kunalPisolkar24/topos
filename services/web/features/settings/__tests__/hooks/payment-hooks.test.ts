import { act, renderHook, waitFor } from "@testing-library/react"
import { beforeEach, describe, expect, it, vi } from "vitest"

import { usePaymentAddressCard } from "@/features/settings/hooks/billing/payment-address/use-payment-address-card"
import { usePaymentAddressUpdate } from "@/features/settings/hooks/billing/payment-address/use-payment-address-update"
import { usePaymentMethodCard } from "@/features/settings/hooks/billing/payment-method/use-payment-method-card"
import { useOpenPaymentMethodUpdate } from "@/features/settings/hooks/billing/payment-method/use-open-payment-method-update"
import { usePaymentMethodUpdate } from "@/features/settings/hooks/billing/payment-method/use-payment-method-update"
import { usePaymentMethodUpdateActivation } from "@/features/settings/hooks/billing/payment-method/use-payment-method-update-activation"
import { usePaymentMethods } from "@/features/settings/hooks/billing/payment-method/use-payment-methods"
import { updatePaymentAddress } from "@/features/settings/services/billing/payment-address"
import { activateUpdatedPaymentMethod } from "@/features/settings/services/billing/payment-method-activation"
import { createPaymentMethodUpdateTransaction } from "@/features/settings/services/billing/payment-methods"
import { AuthedFetchError } from "@/features/settings/services/query-fetcher"
import { openPaddleTransactionCheckout, registerTransactionCheckoutHandlers } from "@/features/upgrade/services/paddle"
import type { PaymentMethod, Subscription } from "@/lib/users/types"
import { createTestQueryClient, deferred, queryClientWrapper } from "@/__tests__/support/test-utils"

const mocks = vi.hoisted(() => ({
  toastAdd: vi.fn(),
  toastPromise: vi.fn((promise: Promise<unknown>) => promise),
  fetchAuthedJson: vi.fn(),
  updatePaymentAddress: vi.fn(),
  fetchPaymentMethods: vi.fn(),
  createPaymentMethodUpdateTransaction: vi.fn(),
  activateUpdatedPaymentMethod: vi.fn(),
  openPaddleTransactionCheckout: vi.fn(),
  registerTransactionCheckoutHandlers: vi.fn(),
  theme: { resolvedTheme: "dark" as string | undefined },
}))

vi.mock("@/components/ui/toast", () => ({
  toast: { add: mocks.toastAdd, promise: mocks.toastPromise },
}))

vi.mock("@/features/settings/services/query-fetcher", () => ({
  fetchAuthedJson: mocks.fetchAuthedJson,
  AuthedFetchError: class AuthedFetchError extends Error {
    constructor(
      message: string,
      readonly code?: string,
    ) {
      super(message)
      this.name = "AuthedFetchError"
    }
  },
}))

vi.mock("@/features/settings/services/billing/payment-address", () => ({
  updatePaymentAddress: mocks.updatePaymentAddress,
}))

vi.mock("@/features/settings/services/billing/payment-methods", () => ({
  fetchPaymentMethods: mocks.fetchPaymentMethods,
  createPaymentMethodUpdateTransaction: mocks.createPaymentMethodUpdateTransaction,
}))

vi.mock("@/features/settings/services/billing/payment-method-activation", () => ({
  activateUpdatedPaymentMethod: mocks.activateUpdatedPaymentMethod,
}))

vi.mock("@/features/upgrade/services/paddle", () => ({
  openPaddleTransactionCheckout: mocks.openPaddleTransactionCheckout,
  registerTransactionCheckoutHandlers: mocks.registerTransactionCheckoutHandlers,
}))

vi.mock("next-themes", () => ({ useTheme: () => ({ resolvedTheme: mocks.theme.resolvedTheme }) }))

function render<T>(hook: () => T, client = createTestQueryClient()) {
  return { client, ...renderHook(hook, { wrapper: queryClientWrapper(client) }) }
}

const billingAddress = {
  addressId: "addr-1",
  countryCode: "US",
  firstLine: "1 Main St",
  secondLine: "",
  region: "IL",
  city: "Springfield",
  postalCode: "62701",
  description: "",
  status: "",
}

function subscription(overrides: Partial<Subscription> = {}): Subscription {
  return {
    id: "sub-1",
    status: "active",
    priceId: "price-1",
    customerId: "cus-1",
    environment: "production",
    currencyCode: "USD",
    currentPeriodStart: null,
    currentPeriodEnd: "2030-07-01T00:00:00.000Z",
    nextBilledAt: null,
    scheduledAction: null,
    scheduledEffectiveAt: null,
    scheduledResumeAt: null,
    cancelRequestedAt: null,
    canceledAt: null,
    pausedAt: null,
    startedAt: null,
    address: billingAddress,
    ...overrides,
  }
}

function paymentMethod(overrides: Partial<PaymentMethod> = {}): PaymentMethod {
  return {
    id: "pm-1",
    customerId: "cus-1",
    type: "card",
    brand: "visa",
    last4: "4242",
    expiryMonth: 3,
    expiryYear: 2031,
    paypalEmail: "",
    environment: "production",
    savedAt: "2030-01-01T00:00:00.000Z",
    ...overrides,
  }
}

const addressValues = {
  firstLine: "2 Oak Ave",
  secondLine: "",
  city: "Springfield",
  region: "IL",
  postalCode: "62701",
  countryCode: "US",
}

beforeEach(() => {
  for (const mock of Object.values(mocks)) {
    if (typeof mock === "function" && "mockReset" in mock) (mock as { mockReset: () => void }).mockReset()
  }
  mocks.toastPromise.mockImplementation((promise: Promise<unknown>) => promise)
  mocks.theme.resolvedTheme = "dark"
  // Default: subscription fetch succeeds inactive-premium free.
  mocks.fetchAuthedJson.mockResolvedValue({ subscription: subscription() })
})

describe("usePaymentAddressUpdate", () => {
  it("caches the returned subscription and toasts success", async () => {
    const updated = subscription({ address: { ...billingAddress, firstLine: "2 Oak Ave" } })
    mocks.updatePaymentAddress.mockResolvedValue(updated)
    const client = createTestQueryClient()
    const { result } = render(() => usePaymentAddressUpdate(), client)

    act(() => result.current.updateAddress(addressValues))
    await waitFor(() => expect(mocks.toastAdd).toHaveBeenCalled())
    expect(updatePaymentAddress).toHaveBeenCalledWith(client, addressValues)
    expect(client.getQueryData(["subscription"])).toEqual(updated)
  })

  it("maps invalid_argument and resets", async () => {
    mocks.updatePaymentAddress.mockRejectedValue(new AuthedFetchError("Unable to load data", "invalid_argument"))
    const { result } = render(() => usePaymentAddressUpdate())
    act(() => result.current.updateAddress(addressValues))
    await waitFor(() => expect(result.current.errorMessage).toBe("Please check the address fields and try again."))
    act(() => result.current.reset())
    await waitFor(() => expect(result.current.errorMessage).toBeNull())
  })
})

describe("usePaymentAddressCard", () => {
  it("formats lines, allows updates for active subscriptions, closes on submit success", async () => {
    const { result } = render(() => usePaymentAddressCard())
    await waitFor(() => expect(result.current.address).not.toBeNull())
    expect(result.current.lines).toEqual(["1 Main St", "Springfield, IL 62701, United States"])
    expect(result.current.canUpdate).toBe(true)

    act(() => result.current.openUpdate())
    expect(result.current.isUpdateOpen).toBe(true)

    mocks.updatePaymentAddress.mockResolvedValue(subscription())
    act(() => result.current.handleSubmit(addressValues))
    await waitFor(() => expect(result.current.isUpdateOpen).toBe(false))
  })

  it.each([["active", true], ["past_due", true], ["canceled", false], ["paused", false]] as const)(
    "canUpdate is %s for status %s",
    async (status, expected) => {
      mocks.fetchAuthedJson.mockResolvedValue({ subscription: subscription({ status }) })
      const { result } = render(() => usePaymentAddressCard())
      await waitFor(() => expect(result.current.canUpdate).toBe(expected))
    },
  )

  it("refetch re-runs the subscription query through the wrapped refetch", async () => {
    const { result } = render(() => usePaymentAddressCard())
    await waitFor(() => expect(result.current.address).not.toBeNull())
    expect(mocks.fetchAuthedJson).toHaveBeenCalledTimes(1)

    mocks.fetchAuthedJson.mockResolvedValue({
      subscription: subscription({ address: { ...billingAddress, city: "Decatur" } }),
    })
    act(() => result.current.refetch())
    await waitFor(() => expect(mocks.fetchAuthedJson).toHaveBeenCalledTimes(2))
    await waitFor(() => expect(result.current.lines[1]).toContain("Decatur"))
  })

  it("shows no lines and cannot update without an address", async () => {
    mocks.fetchAuthedJson.mockResolvedValue({ subscription: subscription({ address: null }) })
    const { result } = render(() => usePaymentAddressCard())
    await waitFor(() => expect(result.current.isPending).toBe(false))
    expect(result.current.address).toBeNull()
    expect(result.current.lines).toEqual([])
    expect(result.current.canUpdate).toBe(false)
  })
})

describe("usePaymentMethods", () => {
  it("loads methods via the service and refetches", async () => {
    mocks.fetchPaymentMethods.mockResolvedValue([paymentMethod()])
    const { result } = render(() => usePaymentMethods())
    await waitFor(() => expect(result.current.paymentMethods).toHaveLength(1))

    mocks.fetchPaymentMethods.mockResolvedValue([])
    act(() => result.current.refetch())
    await waitFor(() => expect(mocks.fetchPaymentMethods).toHaveBeenCalledTimes(2))
    await waitFor(() => expect(result.current.paymentMethods).toEqual([]))
  })

  it("surfaces errors", async () => {
    mocks.fetchPaymentMethods.mockRejectedValue(new Error("down"))
    const { result } = render(() => usePaymentMethods())
    await waitFor(() => expect(result.current.error).not.toBeNull())
    expect(result.current.paymentMethods).toEqual([])
  })
})

describe("useOpenPaymentMethodUpdate", () => {
  it("no-ops while busy or already opening", async () => {
    const gate = deferred<string>()
    mocks.createPaymentMethodUpdateTransaction.mockReturnValue(gate.promise)
    mocks.openPaddleTransactionCheckout.mockResolvedValue(true)
    const busy = renderHook(() => useOpenPaymentMethodUpdate({ isBusy: true }), {
      wrapper: queryClientWrapper(createTestQueryClient()),
    })
    await act(async () => busy.result.current.openUpdate())
    expect(createPaymentMethodUpdateTransaction).not.toHaveBeenCalled()

    const { result } = render(() => useOpenPaymentMethodUpdate({ isBusy: false }))
    let first: Promise<void> | undefined
    act(() => {
      first = result.current.openUpdate()
    })
    await act(async () => result.current.openUpdate())
    await act(async () => {
      gate.resolve("tx-1")
      await first
    })
    expect(createPaymentMethodUpdateTransaction).toHaveBeenCalledTimes(1)
    expect(openPaddleTransactionCheckout).toHaveBeenCalledWith({ transactionId: "tx-1", theme: "dark" })
    // Success leaves the opening state latched until a checkout handler resets it.
    expect(result.current.isOpening).toBe(true)
    act(() => result.current.resetOpening())
    expect(result.current.isOpening).toBe(false)
  })

  it("uses the light theme when not dark and notifies when paddle refuses to open", async () => {
    mocks.theme.resolvedTheme = "light"
    mocks.createPaymentMethodUpdateTransaction.mockResolvedValue("tx-2")
    mocks.openPaddleTransactionCheckout.mockResolvedValue(false)
    const { result } = render(() => useOpenPaymentMethodUpdate({ isBusy: false }))
    await act(async () => result.current.openUpdate())
    expect(openPaddleTransactionCheckout).toHaveBeenCalledWith({ transactionId: "tx-2", theme: "light" })
    expect(mocks.toastAdd).toHaveBeenCalledWith(expect.objectContaining({ type: "error" }))
    expect(result.current.isOpening).toBe(false)
  })

  it("toasts the failed copy and resets when creating the transaction fails", async () => {
    mocks.createPaymentMethodUpdateTransaction.mockRejectedValue(new Error("down"))
    const { result } = render(() => useOpenPaymentMethodUpdate({ isBusy: false }))
    await act(async () => result.current.openUpdate())
    expect(mocks.toastAdd).toHaveBeenCalledWith(
      expect.objectContaining({ title: "Unable to update payment method" }),
    )
    expect(result.current.isOpening).toBe(false)
  })
})

describe("usePaymentMethodUpdateActivation", () => {
  it("activates with the latest previous signature, guards re-entry, and resets", async () => {
    const gate = deferred<void>()
    mocks.activateUpdatedPaymentMethod.mockImplementation(async () => gate.promise)
    const { result, rerender } = renderHook(
      ({ signature }: { signature: string | null }) =>
        usePaymentMethodUpdateActivation({ previousSignature: signature }),
      { wrapper: queryClientWrapper(createTestQueryClient()), initialProps: { signature: "sig-old" } },
    )
    rerender({ signature: "sig-new" })

    act(() => result.current.handleCompleted())
    expect(result.current.isUpdating).toBe(true)
    expect(mocks.toastPromise).toHaveBeenCalled()
    act(() => result.current.handleCompleted())
    await act(async () => gate.resolve())
    await waitFor(() => expect(result.current.isUpdating).toBe(false))
    expect(activateUpdatedPaymentMethod).toHaveBeenCalledTimes(1)
    expect(activateUpdatedPaymentMethod).toHaveBeenCalledWith(expect.anything(), "sig-new")
  })

  it("resets after activation failure", async () => {
    mocks.activateUpdatedPaymentMethod.mockRejectedValue(new Error("update-timeout"))
    const { result } = render(() => usePaymentMethodUpdateActivation({ previousSignature: null }))
    act(() => result.current.handleCompleted())
    await waitFor(() => expect(result.current.isUpdating).toBe(false))
    expect(mocks.activateUpdatedPaymentMethod).toHaveBeenCalledTimes(1)
    act(() => result.current.handleClosed())
    expect(result.current.isUpdating).toBe(false)
  })
})

describe("usePaymentMethodUpdate facade", () => {
  it("registers transaction handlers, unregisters on unmount, and derives status", async () => {
    const gate = deferred<string>()
    mocks.createPaymentMethodUpdateTransaction.mockReturnValue(gate.promise)
    mocks.openPaddleTransactionCheckout.mockResolvedValue(true)
    mocks.activateUpdatedPaymentMethod.mockResolvedValue(undefined)

    const { result, unmount } = render(() => usePaymentMethodUpdate({ previousSignature: "sig" }))
    expect(result.current.status).toBe("idle")
    expect(registerTransactionCheckoutHandlers).toHaveBeenCalledWith({
      onCompleted: expect.any(Function),
      onClosed: expect.any(Function),
    })

    let opening: Promise<void> | undefined
    act(() => {
      opening = result.current.openUpdate()
    })
    await waitFor(() => expect(result.current.status).toBe("opening"))

    const handlers = vi.mocked(registerTransactionCheckoutHandlers).mock.calls.at(-1)?.[0] as {
      onCompleted: () => void
      onClosed: () => void
    }
    act(() => handlers.onCompleted())
    await waitFor(() => expect(result.current.status).toBe("updating"))

    await act(async () => {
      gate.resolve("tx-1")
      await opening
    })
    await waitFor(() => expect(result.current.status).toBe("idle"))

    unmount()
    expect(registerTransactionCheckoutHandlers).toHaveBeenLastCalledWith(null)
  })

  it("closing checkout resets the opening state back to idle", async () => {
    mocks.createPaymentMethodUpdateTransaction.mockResolvedValue("tx-9")
    mocks.openPaddleTransactionCheckout.mockResolvedValue(true)
    const { result } = render(() => usePaymentMethodUpdate({ previousSignature: null }))
    await act(async () => result.current.openUpdate())
    await waitFor(() => expect(result.current.status).toBe("opening"))

    const handlers = vi.mocked(registerTransactionCheckoutHandlers).mock.calls.at(-1)?.[0] as {
      onCompleted: () => void
      onClosed: () => void
    }
    act(() => handlers.onClosed())
    await waitFor(() => expect(result.current.status).toBe("idle"))
  })
})

describe("usePaymentMethodCard", () => {
  it("describes the latest method and enables updates for active subscriptions", async () => {
    mocks.fetchPaymentMethods.mockResolvedValue([paymentMethod()])
    const { result } = render(() => usePaymentMethodCard())
    await waitFor(() => expect(result.current.details).toEqual({ title: "Visa •••• 4242", subtitle: "Expires 03/2031" }))
    expect(result.current.canUpdate).toBe(true)
    expect(result.current.isPending).toBe(false)
  })

  it("pends while the subscription loads after methods resolve", async () => {
    mocks.fetchPaymentMethods.mockResolvedValue([paymentMethod()])
    const gate = deferred<unknown>()
    mocks.fetchAuthedJson.mockReturnValue(gate.promise)
    const { result } = render(() => usePaymentMethodCard())
    await waitFor(() => expect(result.current.details).not.toBeNull())
    expect(result.current.isPending).toBe(true)

    await act(async () => gate.resolve({ subscription: subscription({ status: "canceled" }) }))
    await waitFor(() => expect(result.current.isPending).toBe(false))
    expect(result.current.canUpdate).toBe(false)
  })

  it("is not pending and surfaces the error when methods fail", async () => {
    mocks.fetchPaymentMethods.mockRejectedValue(new Error("down"))
    const { result } = render(() => usePaymentMethodCard())
    await waitFor(() => expect(result.current.error).not.toBeNull())
    expect(result.current.isPending).toBe(false)
    expect(result.current.details).toBeNull()
  })

  it("passes the latest method signature to the update activation flow", async () => {
    mocks.fetchPaymentMethods.mockResolvedValue([paymentMethod({ savedAt: "2030-02-02T00:00:00.000Z" })])
    mocks.activateUpdatedPaymentMethod.mockResolvedValue(undefined)
    const { result } = render(() => usePaymentMethodCard())
    await waitFor(() => expect(result.current.details).not.toBeNull())

    const handlers = vi.mocked(registerTransactionCheckoutHandlers).mock.calls.at(-1)?.[0] as {
      onCompleted: () => void
    }
    act(() => handlers.onCompleted())
    await waitFor(() => expect(mocks.activateUpdatedPaymentMethod).toHaveBeenCalled())
    expect(activateUpdatedPaymentMethod).toHaveBeenCalledWith(
      expect.anything(),
      "pm-1|2030-02-02T00:00:00.000Z",
    )
  })
})
