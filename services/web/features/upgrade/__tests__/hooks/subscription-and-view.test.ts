import { act, renderHook, waitFor } from "@testing-library/react"
import { beforeEach, describe, expect, it, vi } from "vitest"

import { useSubscription } from "@/features/upgrade/hooks/use-subscription"
import { useUpgradeView } from "@/features/upgrade/hooks/use-upgrade-view"
import { fetchAuthedJson } from "@/features/settings/services/query-fetcher"
import { createTestQueryClient, queryClientWrapper } from "@/__tests__/support/test-utils"

const mocks = vi.hoisted(() => ({
  fetchAuthedJson: vi.fn(),
  replace: vi.fn(),
  back: vi.fn(),
  usageState: {
    usage: null as null | { premium: boolean },
    isPending: true,
    error: null as Error | null,
    refetch: vi.fn(),
  },
  checkoutState: {
    status: "ready" as string,
    openCheckout: vi.fn(async () => undefined),
  },
  checkoutOptions: null as null | { onActivated: () => void; enabled: boolean },
}))

vi.mock("@/features/settings/services/query-fetcher", () => ({
  fetchAuthedJson: mocks.fetchAuthedJson,
}))

vi.mock("next/navigation", () => ({
  useRouter: () => ({ replace: mocks.replace, back: mocks.back }),
}))

vi.mock("@/features/settings/hooks/use-usage", () => ({
  useUsage: () => mocks.usageState,
}))

vi.mock("@/features/upgrade/hooks/checkout/use-paddle-checkout", () => ({
  usePaddleCheckout: (options: { onActivated: () => void; enabled: boolean }) => {
    mocks.checkoutOptions = options
    return mocks.checkoutState
  },
}))

const wrapper = () => queryClientWrapper(createTestQueryClient())

beforeEach(() => {
  mocks.fetchAuthedJson.mockReset()
  mocks.replace.mockClear()
  mocks.back.mockClear()
  mocks.usageState.usage = null
  mocks.usageState.isPending = true
  mocks.usageState.error = null
  mocks.usageState.refetch.mockClear()
  mocks.checkoutState.status = "ready"
  mocks.checkoutState.openCheckout.mockClear()
})

describe("useSubscription", () => {
  it("does not fetch while disabled but refetch works", async () => {
    mocks.fetchAuthedJson.mockResolvedValue({ subscription: { id: "s1" } })
    const { result } = renderHook(() => useSubscription({ enabled: false }), { wrapper: wrapper() })
    expect(mocks.fetchAuthedJson).not.toHaveBeenCalled()
    expect(result.current.subscription).toBeNull()

    let data: unknown
    await act(async () => {
      data = (await result.current.refetch()).data
    })
    expect(data).toMatchObject({ id: "s1" })
    await waitFor(() => expect(result.current.subscription).toMatchObject({ id: "s1" }))
  })

  it("fetches by default and unwraps the subscription", async () => {
    mocks.fetchAuthedJson.mockResolvedValue({ subscription: { id: "s2" } })
    const { result } = renderHook(() => useSubscription(), { wrapper: wrapper() })
    await waitFor(() => expect(result.current.subscription).toMatchObject({ id: "s2" }))
    expect(fetchAuthedJson).toHaveBeenCalledWith("/api/subscription", expect.anything())
    expect(result.current.isPending).toBe(false)
    expect(result.current.isRefetching).toBe(false)
  })

  it("exposes fetch errors with a null subscription", async () => {
    mocks.fetchAuthedJson.mockRejectedValue(new Error("down"))
    const { result } = renderHook(() => useSubscription(), { wrapper: wrapper() })
    await waitFor(() => expect(result.current.error).not.toBeNull())
    expect(result.current.subscription).toBeNull()
  })
})

describe("useUpgradeView", () => {
  const plan = {
    id: "flare",
    name: "Flare",
    description: "",
    price: { monthly: "$10", yearly: "$96" },
    features: [],
    cta: "Upgrade",
  }

  it("passes usage state through, wires retry/back, and derives CTA state", () => {
    const { result } = renderHook(() => useUpgradeView(), { wrapper: wrapper() })
    expect(result.current.isPending).toBe(true)
    expect(result.current.usage).toBeNull()
    expect(result.current.ctaStateForPlan(plan as never)).toEqual({ label: "Upgrade", disabled: false })
    expect(result.current.showComingSoonNote).toBe(false)

    act(() => result.current.onRetry())
    expect(mocks.usageState.refetch).toHaveBeenCalled()
    act(() => result.current.onBack())
    expect(mocks.back).toHaveBeenCalled()
    expect(result.current.openCheckout).toBe(mocks.checkoutState.openCheckout)
  })

  it("shows the coming-soon note and disabled CTA while unconfigured", () => {
    mocks.checkoutState.status = "unconfigured"
    const { result } = renderHook(() => useUpgradeView(), { wrapper: wrapper() })
    expect(result.current.showComingSoonNote).toBe(true)
    expect(result.current.ctaStateForPlan(plan as never)).toEqual({ label: "Coming soon", disabled: true })
  })

  it("checkout activation routes back to chat, and enabled mirrors the usage gate", async () => {
    mocks.usageState.isPending = false
    mocks.usageState.usage = { premium: false }
    renderHook(() => useUpgradeView(), { wrapper: wrapper() })
    expect(mocks.checkoutOptions?.enabled).toBe(true)

    act(() => mocks.checkoutOptions?.onActivated())
    expect(mocks.replace).toHaveBeenCalledWith("/chat")
  })

  it("checkout stays disabled while usage is pending", () => {
    renderHook(() => useUpgradeView(), { wrapper: wrapper() })
    expect(mocks.checkoutOptions?.enabled).toBe(false)
  })

  it("redirects premium users to chat", () => {
    mocks.usageState.isPending = false
    mocks.usageState.usage = { premium: true }
    renderHook(() => useUpgradeView(), { wrapper: wrapper() })
    expect(mocks.replace).toHaveBeenCalledWith("/chat")
  })

  it("does not redirect while pending, on error, or without a premium usage", () => {
    const { rerender } = renderHook(() => useUpgradeView(), { wrapper: wrapper() })
    expect(mocks.replace).not.toHaveBeenCalled()

    mocks.usageState.isPending = false
    mocks.usageState.error = new Error("down")
    rerender()
    expect(mocks.replace).not.toHaveBeenCalled()

    mocks.usageState.error = null
    mocks.usageState.usage = { premium: false }
    rerender()
    expect(mocks.replace).not.toHaveBeenCalled()
  })
})
