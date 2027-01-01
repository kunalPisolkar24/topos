import { act, renderHook, waitFor } from "@testing-library/react"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"

import { useLogoutAction } from "@/features/chat/hooks/layout/user-menu/use-logout-action"
import { useMenuNavigation } from "@/features/chat/hooks/layout/user-menu/use-menu-navigation"
import { useUpgradeEligibility } from "@/features/chat/hooks/layout/user-menu/use-upgrade-eligibility"
import { useUserIdentity } from "@/features/chat/hooks/layout/user-menu/use-user-identity"
import { useUserMenu } from "@/features/chat/hooks/layout/user-menu/use-user-menu"
import { createTestQueryClient, jsonResponse, queryClientWrapper } from "@/__tests__/support/test-utils"

const mocks = vi.hoisted(() => ({
  session: { data: null as null | { user: { name?: string; email?: string; image?: string } }, status: "unauthenticated" as string },
  signOut: vi.fn(async () => undefined),
  usage: null as null | { premium: boolean },
  push: vi.fn(),
  setTheme: vi.fn(),
  theme: { resolvedTheme: undefined as string | undefined },
  isMobile: false,
}))

vi.mock("next-auth/react", () => ({
  useSession: () => mocks.session,
  signOut: mocks.signOut,
}))

vi.mock("@/features/settings/hooks/use-usage", () => ({
  useUsage: () => ({ usage: mocks.usage, isPending: false, error: null, refetch: vi.fn(), isRefetching: false }),
}))

vi.mock("next-themes", () => ({
  useTheme: () => ({ resolvedTheme: mocks.theme.resolvedTheme, setTheme: mocks.setTheme }),
}))

vi.mock("next/navigation", () => ({
  useRouter: () => ({ push: mocks.push, replace: vi.fn(), back: vi.fn() }),
}))

vi.mock("@/hooks/use-mobile", () => ({ useIsMobile: () => mocks.isMobile }))

const wrapper = () => queryClientWrapper(createTestQueryClient())
const fetchMock = vi.fn()

beforeEach(() => {
  mocks.session = { data: null, status: "unauthenticated" }
  mocks.signOut.mockClear()
  mocks.usage = null
  mocks.push.mockClear()
  mocks.setTheme.mockClear()
  mocks.theme.resolvedTheme = undefined
  mocks.isMobile = false
  vi.stubGlobal("fetch", fetchMock)
  fetchMock.mockReset()
  fetchMock.mockResolvedValue(jsonResponse({}))
})

afterEach(() => vi.unstubAllGlobals())

describe("useUserIdentity", () => {
  it("defaults to guest copy while unauthenticated", () => {
    const { result } = renderHook(() => useUserIdentity())
    expect(result.current).toMatchObject({
      userName: "Guest",
      userEmail: "Not signed in",
      avatarAltName: "User",
      tooltipLabel: "Account",
      initials: "U",
      isAuthenticated: false,
    })
    expect(result.current.userImage).toBeUndefined()
  })

  it("maps the authenticated user and initials", () => {
    mocks.session = {
      data: { user: { name: "ada lovelace", email: "ada@example.com", image: "img.png" } },
      status: "authenticated",
    }
    const { result } = renderHook(() => useUserIdentity())
    expect(result.current).toMatchObject({
      userName: "ada lovelace",
      userEmail: "ada@example.com",
      userImage: "img.png",
      avatarAltName: "ada lovelace",
      tooltipLabel: "ada lovelace",
      initials: "AL",
      isAuthenticated: true,
    })
  })

  it("is not authenticated when the session has no user", () => {
    mocks.session = { data: null, status: "authenticated" }
    const { result } = renderHook(() => useUserIdentity())
    expect(result.current.isAuthenticated).toBe(false)
  })
})

describe("useUpgradeEligibility", () => {
  it.each([
    [null, false],
    [{ premium: false }, true],
    [{ premium: true }, false],
  ] as const)("usage %j -> showUpgrade %s", (usage, expected) => {
    mocks.usage = usage as { premium: boolean } | null
    const { result } = renderHook(() => useUpgradeEligibility())
    expect(result.current.showUpgrade).toBe(expected)
  })
})

describe("useMenuNavigation", () => {
  it("plain navigations just push; drawer navigations close + onNavigate first", () => {
    const onNavigate = vi.fn()
    const closeDrawer = vi.fn()
    const { result } = renderHook(() => useMenuNavigation({ onNavigate, closeDrawer }))

    act(() => result.current.selectUpgrade())
    act(() => result.current.goToSettings())
    act(() => result.current.goToLogin())
    expect(mocks.push).toHaveBeenCalledTimes(3)
    expect(closeDrawer).not.toHaveBeenCalled()

    act(() => result.current.selectUpgradeFromDrawer())
    act(() => result.current.goToSettingsFromDrawer())
    act(() => result.current.goToLoginFromDrawer())
    expect(closeDrawer).toHaveBeenCalledTimes(3)
    expect(onNavigate).toHaveBeenCalledTimes(3)
    expect(mocks.push.mock.calls.map((c) => c[0])).toEqual([
      "/upgrade",
      "/settings",
      "/login",
      "/upgrade",
      "/settings",
      "/login",
    ])
  })

  it("drawer navigation tolerates a missing onNavigate", () => {
    const closeDrawer = vi.fn()
    const { result } = renderHook(() => useMenuNavigation({ closeDrawer }))
    act(() => result.current.goToLoginFromDrawer())
    expect(closeDrawer).toHaveBeenCalled()
    expect(mocks.push).toHaveBeenCalledWith("/login")
  })
})

describe("useLogoutAction", () => {
  it("signOut revokes the session and reports pending state (via settings useLogout)", async () => {
    const { result } = renderHook(() => useLogoutAction(), { wrapper: wrapper() })
    expect(result.current.logoutPending).toBe(false)
    act(() => result.current.signOut())
    await waitFor(() => expect(mocks.signOut).toHaveBeenCalledWith({ callbackUrl: "/login" }))
    expect(fetchMock).toHaveBeenCalledWith("/api/session/logout", { method: "POST" })
  })
})

describe("useUserMenu facade", () => {
  it("composes identity, theme, drawer, upgrade eligibility, navigation and sign-out", async () => {
    mocks.session = {
      data: { user: { name: "Ada", email: "ada@example.com" } },
      status: "authenticated",
    }
    mocks.usage = { premium: false }
    mocks.theme.resolvedTheme = "dark"
    mocks.isMobile = true
    const onNavigate = vi.fn()
    const { result } = renderHook(() => useUserMenu({ onNavigate }), { wrapper: wrapper() })

    expect(result.current.userName).toBe("Ada")
    expect(result.current.isDark).toBe(true)
    expect(result.current.isMobile).toBe(true)
    expect(result.current.showUpgrade).toBe(true)
    expect(result.current.themeToggleLabel).toBe("Light mode")

    act(() => result.current.toggleTheme())
    expect(mocks.setTheme).toHaveBeenCalledWith("light")

    act(() => result.current.setDrawerOpen(true))
    expect(result.current.drawerOpen).toBe(true)
    act(() => result.current.goToSettingsFromDrawer())
    expect(result.current.drawerOpen).toBe(false)
    expect(onNavigate).toHaveBeenCalled()
    expect(mocks.push).toHaveBeenCalledWith("/settings")

    act(() => result.current.signOutFromDrawer())
    await waitFor(() => expect(mocks.signOut).toHaveBeenCalled())
  })

  it("light theme toggles to dark with the dark-mode label", () => {
    mocks.theme.resolvedTheme = "light"
    const { result } = renderHook(() => useUserMenu(), { wrapper: wrapper() })
    expect(result.current.isDark).toBe(false)
    expect(result.current.themeToggleLabel).toBe("Dark mode")
    act(() => result.current.toggleTheme())
    expect(mocks.setTheme).toHaveBeenCalledWith("dark")
  })
})
