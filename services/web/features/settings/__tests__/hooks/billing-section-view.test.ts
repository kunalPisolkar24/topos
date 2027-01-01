import { act, renderHook, waitFor } from "@testing-library/react"
import { beforeEach, describe, expect, it, vi } from "vitest"

import { useBillingSection } from "@/features/settings/hooks/billing/use-billing-section"
import { useSettingsView } from "@/features/settings/hooks/layout/use-settings-view"
import { fetchAuthedJson } from "@/features/settings/services/query-fetcher"
import type { Usage } from "@/lib/users/types"
import { createTestQueryClient, queryClientWrapper } from "@/__tests__/support/test-utils"

const mocks = vi.hoisted(() => ({
  fetchAuthedJson: vi.fn(),
  push: vi.fn(),
  replace: vi.fn(),
  searchParams: new URLSearchParams(),
  inView: true,
  useInView: vi.fn(() => true),
}))

vi.mock("@/features/settings/services/query-fetcher", () => ({
  fetchAuthedJson: mocks.fetchAuthedJson,
}))

vi.mock("framer-motion", () => ({ useInView: mocks.useInView }))

vi.mock("next/navigation", () => ({
  useRouter: () => ({ push: mocks.push, replace: mocks.replace }),
  usePathname: () => "/settings",
  useSearchParams: () => mocks.searchParams,
}))

function render<T>(hook: () => T, client = createTestQueryClient()) {
  return { client, ...renderHook(hook, { wrapper: queryClientWrapper(client) }) }
}

beforeEach(() => {
  mocks.fetchAuthedJson.mockReset()
  mocks.push.mockClear()
  mocks.replace.mockClear()
  mocks.searchParams = new URLSearchParams()
  mocks.useInView.mockClear()
  mocks.useInView.mockReturnValue(mocks.inView)
})

describe("useBillingSection", () => {
  it("loads usage, feeds premium usage into the plan card, and navigates to upgrade", async () => {
    const usage = { dailyCount: 1, totalCount: 2, remaining: 3, dailyLimit: 5, premium: true } as Usage
    mocks.fetchAuthedJson.mockImplementation(async (url: string) =>
      url === "/api/usage" ? { usage } : { subscription: null },
    )
    const { result } = render(() => useBillingSection())

    await waitFor(() => expect(result.current.planCard.display).toMatchObject({ kind: "active", isPremium: true }))
    expect(result.current.usage).toEqual(usage)
    expect(result.current.hasSeenTransactions).toBe(true)
    expect(mocks.useInView).toHaveBeenCalledWith(
      result.current.transactionsRef,
      expect.objectContaining({ once: true }),
    )

    act(() => result.current.onUpgrade())
    expect(mocks.push).toHaveBeenCalledWith("/upgrade")
  })

  it("defaults premium usage to false while usage loads and reflects in-view state", async () => {
    mocks.inView = false
    mocks.useInView.mockReturnValue(false)
    mocks.fetchAuthedJson.mockImplementation(async (url: string) =>
      url === "/api/usage"
        ? { usage: { dailyCount: 0, totalCount: 0, remaining: 5, dailyLimit: 5, premium: false } }
        : { subscription: null },
    )
    const { result } = render(() => useBillingSection())
    await waitFor(() => expect(result.current.usage).not.toBeNull())
    expect(result.current.planCard.display).toMatchObject({ kind: "free", isPremium: false })
    expect(result.current.hasSeenTransactions).toBe(false)
  })
})

describe("useSettingsView", () => {
  it("starts on profile without link params and leaves the URL alone", () => {
    const { result } = render(() => useSettingsView())
    expect(result.current.activeSection).toBe("profile")
    expect(mocks.replace).not.toHaveBeenCalled()

    act(() => result.current.onSectionChange("billing"))
    expect(result.current.activeSection).toBe("billing")
  })

  it("starts on account and strips link params (keeping others, scroll off)", async () => {
    mocks.searchParams = new URLSearchParams("link=linked&provider=google&foo=bar")
    const { result } = render(() => useSettingsView())
    expect(result.current.activeSection).toBe("account")
    await waitFor(() =>
      expect(mocks.replace).toHaveBeenCalledWith("/settings?foo=bar", { scroll: false }),
    )
  })

  it("strips to the bare pathname when no params remain", async () => {
    mocks.searchParams = new URLSearchParams("link_error=service_unavailable&provider=github")
    const { result } = render(() => useSettingsView())
    expect(result.current.activeSection).toBe("account")
    await waitFor(() => expect(mocks.replace).toHaveBeenCalledWith("/settings", { scroll: false }))
  })

  it("fetchAuthedJson mock is wired for the section queries", () => {
    expect(fetchAuthedJson).toBe(mocks.fetchAuthedJson)
  })
})
