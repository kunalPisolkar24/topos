import { act, renderHook, waitFor } from "@testing-library/react"
import { beforeEach, describe, expect, it, vi } from "vitest"

import { useCheckoutActivation } from "@/features/upgrade/hooks/checkout/use-checkout-activation"
import { useOpenPaddleCheckout } from "@/features/upgrade/hooks/checkout/use-open-paddle-checkout"
import { usePaddleCheckout } from "@/features/upgrade/hooks/checkout/use-paddle-checkout"
import { usePaddleInitialization } from "@/features/upgrade/hooks/checkout/use-paddle-initialization"
import { initPaddle, openPaddleCheckout, registerCheckoutHandlers } from "@/features/upgrade/services/paddle"
import { deferred, queryClientWrapper } from "@/__tests__/support/test-utils"

const mocks = vi.hoisted(() => ({
  toastAdd: vi.fn(),
  toastPromise: vi.fn((promise: Promise<unknown>) => promise),
  initPaddle: vi.fn(),
  openPaddleCheckout: vi.fn(),
  registerCheckoutHandlers: vi.fn(),
  activateCheckout: vi.fn(),
  refetchMe: vi.fn(),
  refetchSubscription: vi.fn(),
  theme: { resolvedTheme: "dark" as string | undefined },
  paddleConfigured: true,
}))

vi.mock("@/components/ui/toast", () => ({
  toast: { add: mocks.toastAdd, promise: mocks.toastPromise },
}))

vi.mock("@/features/upgrade/services/paddle", () => ({
  initPaddle: mocks.initPaddle,
  openPaddleCheckout: mocks.openPaddleCheckout,
  registerCheckoutHandlers: mocks.registerCheckoutHandlers,
}))

vi.mock("@/features/upgrade/services/checkout-activation", () => ({
  activateCheckout: mocks.activateCheckout,
}))

vi.mock("@/features/settings/hooks/use-me", () => ({
  useMe: () => ({ refetch: mocks.refetchMe }),
}))

vi.mock("@/features/upgrade/hooks/use-subscription", () => ({
  useSubscription: () => ({ refetch: mocks.refetchSubscription }),
}))

vi.mock("next-themes", () => ({
  useTheme: () => ({ resolvedTheme: mocks.theme.resolvedTheme }),
}))

vi.mock("@/lib/config/public-env", () => ({
  publicEnv: {
    paddle: {
      get isConfigured() {
        return mocks.paddleConfigured
      },
      priceIds: { monthly: "price-monthly", yearly: "price-yearly" },
    },
  },
}))

const wrapper = queryClientWrapper()

beforeEach(() => {
  mocks.toastAdd.mockClear()
  mocks.toastPromise.mockClear()
  mocks.initPaddle.mockReset()
  mocks.openPaddleCheckout.mockReset()
  mocks.registerCheckoutHandlers.mockClear()
  mocks.activateCheckout.mockReset()
  mocks.refetchMe.mockReset()
  mocks.refetchSubscription.mockReset()
  mocks.theme.resolvedTheme = "dark"
  mocks.paddleConfigured = true
})

describe("usePaddleInitialization", () => {
  it("stays initializing and does not init while disabled", () => {
    const { result } = renderHook(() => usePaddleInitialization({ enabled: false }), { wrapper })
    expect(result.current).toBe("initializing")
    expect(initPaddle).not.toHaveBeenCalled()
  })

  it("starts unconfigured and never inits when paddle is not configured", () => {
    mocks.paddleConfigured = false
    const { result } = renderHook(() => usePaddleInitialization({ enabled: true }), { wrapper })
    expect(result.current).toBe("unconfigured")
    expect(initPaddle).not.toHaveBeenCalled()
  })

  it("becomes ready after a successful init", async () => {
    mocks.initPaddle.mockResolvedValue({ Checkout: { open: vi.fn() } })
    const { result } = renderHook(() => usePaddleInitialization({ enabled: true }), { wrapper })
    await waitFor(() => expect(result.current).toBe("ready"))
  })

  it("falls back to unconfigured with a toast when init resolves empty or rejects", async () => {
    mocks.initPaddle.mockResolvedValueOnce(undefined)
    const first = renderHook(() => usePaddleInitialization({ enabled: true }), { wrapper })
    await waitFor(() => expect(first.result.current).toBe("unconfigured"))
    expect(mocks.toastAdd).toHaveBeenCalledWith(expect.objectContaining({ type: "error" }))
    first.unmount()

    mocks.toastAdd.mockClear()
    mocks.initPaddle.mockRejectedValueOnce(new Error("cdn down"))
    const second = renderHook(() => usePaddleInitialization({ enabled: true }), { wrapper })
    await waitFor(() => expect(second.result.current).toBe("unconfigured"))
    expect(mocks.toastAdd).toHaveBeenCalled()
  })

  it("ignores a late init rejection after unmount (no toast)", async () => {
    const gate = deferred<unknown>()
    mocks.initPaddle.mockReturnValue(gate.promise)
    const { unmount } = renderHook(() => usePaddleInitialization({ enabled: true }), { wrapper })
    unmount()
    await act(async () => {
      gate.reject(new Error("late failure"))
      await Promise.resolve()
    })
    expect(mocks.toastAdd).not.toHaveBeenCalled()
  })

  it("ignores a late init resolution after unmount", async () => {
    const gate = deferred<unknown>()
    mocks.initPaddle.mockReturnValue(gate.promise)
    const { unmount } = renderHook(() => usePaddleInitialization({ enabled: true }), { wrapper })
    unmount()
    await act(async () => gate.resolve({}))
  })
})

describe("useCheckoutActivation", () => {
  it("activates once, shows toast.promise, calls the latest onActivated, and resets", async () => {
    const gate = deferred<void>()
    let activationInput: { onActivated: () => void; refetchSubscription: unknown } | null = null
    mocks.activateCheckout.mockImplementation(async (input: never) => {
      activationInput = input
      await gate.promise
      ;(input as { onActivated: () => void }).onActivated()
    })
    const onActivated = vi.fn()
    const { result } = renderHook(() => useCheckoutActivation({ onActivated }), { wrapper })

    act(() => result.current.handleCheckoutCompleted())
    expect(result.current.isActivating).toBe(true)
    expect(mocks.toastPromise).toHaveBeenCalledWith(
      expect.any(Promise),
      expect.objectContaining({
        loading: expect.objectContaining({ type: "loading" }),
        success: expect.objectContaining({ type: "success" }),
        error: expect.objectContaining({ type: "warning" }),
      }),
    )
    expect(activationInput).toMatchObject({ refetchSubscription: mocks.refetchSubscription })

    act(() => result.current.handleCheckoutCompleted())
    await act(async () => gate.resolve())
    await waitFor(() => expect(result.current.isActivating).toBe(false))
    expect(mocks.activateCheckout).toHaveBeenCalledTimes(1)
    expect(onActivated).toHaveBeenCalledTimes(1)
  })

  it("uses the most recent onActivated callback", async () => {
    mocks.activateCheckout.mockImplementation(async (input: { onActivated: () => void }) => {
      input.onActivated()
    })
    const first = vi.fn()
    const second = vi.fn()
    const { result, rerender } = renderHook(
      ({ onActivated }: { onActivated: () => void }) => useCheckoutActivation({ onActivated }),
      { wrapper, initialProps: { onActivated: first } },
    )
    rerender({ onActivated: second })
    act(() => result.current.handleCheckoutCompleted())
    await waitFor(() => expect(second).toHaveBeenCalledTimes(1))
    expect(first).not.toHaveBeenCalled()
  })

  it("resets activating state when activation fails", async () => {
    mocks.activateCheckout.mockRejectedValue(new Error("activation-timeout"))
    const { result } = renderHook(() => useCheckoutActivation({ onActivated: vi.fn() }), { wrapper })
    act(() => result.current.handleCheckoutCompleted())
    await waitFor(() => expect(result.current.isActivating).toBe(false))
    // A second completion is allowed after the failure settles.
    act(() => result.current.handleCheckoutCompleted())
    await waitFor(() => expect(mocks.activateCheckout).toHaveBeenCalledTimes(2))
  })

  it("handleCheckoutClosed is ignored while activating and keeps the re-entry guard", async () => {
    const gate = deferred<void>()
    mocks.activateCheckout.mockImplementation(async () => gate.promise)
    const { result } = renderHook(() => useCheckoutActivation({ onActivated: vi.fn() }), { wrapper })

    act(() => result.current.handleCheckoutClosed())
    expect(result.current.isActivating).toBe(false)

    act(() => result.current.handleCheckoutCompleted())
    expect(result.current.isActivating).toBe(true)
    act(() => result.current.handleCheckoutClosed())
    expect(result.current.isActivating).toBe(true)
    act(() => result.current.handleCheckoutCompleted())
    await act(async () => gate.resolve())
    await waitFor(() => expect(mocks.activateCheckout).toHaveBeenCalledTimes(1))
    await waitFor(() => expect(result.current.isActivating).toBe(false))
  })
})

describe("useOpenPaddleCheckout", () => {
  it("ignores non-premium plans without refetching the user", async () => {
    const { result } = renderHook(() => useOpenPaddleCheckout(), { wrapper })
    await act(async () => result.current.openCheckout("spark", "monthly"))
    expect(mocks.refetchMe).not.toHaveBeenCalled()
    expect(openPaddleCheckout).not.toHaveBeenCalled()
  })

  it("opens checkout with the monthly flare price and dark theme", async () => {
    mocks.refetchMe.mockResolvedValue({ data: { id: "u1", email: "ada@example.com" } })
    mocks.openPaddleCheckout.mockResolvedValue(true)
    const { result } = renderHook(() => useOpenPaddleCheckout(), { wrapper })
    await act(async () => result.current.openCheckout("flare", "monthly"))
    expect(openPaddleCheckout).toHaveBeenCalledWith({
      priceId: "price-monthly",
      email: "ada@example.com",
      userId: "u1",
      theme: "dark",
    })
    expect(mocks.toastAdd).not.toHaveBeenCalled()
  })

  it("falls back to the light theme and yearly price", async () => {
    mocks.theme.resolvedTheme = undefined
    mocks.refetchMe.mockResolvedValue({ data: { id: "u1", email: "ada@example.com" } })
    mocks.openPaddleCheckout.mockResolvedValue(true)
    const { result } = renderHook(() => useOpenPaddleCheckout(), { wrapper })
    await act(async () => result.current.openCheckout("flare", "yearly"))
    expect(openPaddleCheckout).toHaveBeenCalledWith(expect.objectContaining({ priceId: "price-yearly", theme: "light" }))
  })

  it.each([[{ data: null }], [{ data: { id: "u1" } }], [{ data: { email: "a@b.c" } }]])(
    "does nothing when the user is incomplete (%#)",
    async (refetchResult) => {
    mocks.refetchMe.mockResolvedValue(refetchResult)
    const { result } = renderHook(() => useOpenPaddleCheckout(), { wrapper })
    await act(async () => result.current.openCheckout("flare", "monthly"))
    expect(openPaddleCheckout).not.toHaveBeenCalled()
  })

  it("notifies a load error when paddle is not configured/opened", async () => {
    mocks.refetchMe.mockResolvedValue({ data: { id: "u1", email: "ada@example.com" } })
    mocks.openPaddleCheckout.mockResolvedValue(false)
    const { result } = renderHook(() => useOpenPaddleCheckout(), { wrapper })
    await act(async () => result.current.openCheckout("flare", "monthly"))
    expect(mocks.toastAdd).toHaveBeenCalledWith(expect.objectContaining({ type: "error" }))
  })
})

describe("usePaddleCheckout facade", () => {
  it("registers handlers, mirrors init status, then reports activating while checkout completes", async () => {
    mocks.initPaddle.mockResolvedValue({ Checkout: { open: vi.fn() } })
    const gate = deferred<void>()
    mocks.activateCheckout.mockImplementation(async () => gate.promise)
    const onActivated = vi.fn()
    const { result } = renderHook(() => usePaddleCheckout({ onActivated, enabled: true }), { wrapper })

    await waitFor(() => expect(vi.mocked(registerCheckoutHandlers)).toHaveBeenCalled())
    await waitFor(() => expect(result.current.status).toBe("ready"))

    const handlers = vi.mocked(registerCheckoutHandlers).mock.calls.at(-1)?.[0] as {
      onCompleted: () => void
      onClosed: () => void
    }
    act(() => handlers.onCompleted())
    await waitFor(() => expect(result.current.status).toBe("activating"))

    await act(async () => gate.resolve())
    await waitFor(() => expect(result.current.status).toBe("ready"))
  })

  it("delegates openCheckout to the leaf hook", async () => {
    mocks.initPaddle.mockResolvedValue({ Checkout: { open: vi.fn() } })
    const { result } = renderHook(() => usePaddleCheckout({ onActivated: vi.fn(), enabled: false }), { wrapper })
    await act(async () => result.current.openCheckout("spark", "monthly"))
    expect(mocks.refetchMe).not.toHaveBeenCalled()
  })
})
