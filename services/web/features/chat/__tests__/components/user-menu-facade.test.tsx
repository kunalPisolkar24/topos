import { render, screen } from "@testing-library/react"
import { beforeEach, describe, expect, it, vi } from "vitest"

import type { UseUserMenuReturn } from "@/features/chat/hooks/layout/user-menu/interfaces"

const h = vi.hoisted(() => ({
  menu: null as unknown as UseUserMenuReturn,
  hookOptions: null as unknown,
  drawerProps: null as Record<string, unknown> | null,
  dropdownProps: null as Record<string, unknown> | null,
}))

vi.mock("@/features/chat/hooks/layout/user-menu/use-user-menu", () => ({
  useUserMenu: (options: unknown) => {
    h.hookOptions = options
    return h.menu
  },
}))

vi.mock("@/features/chat/components/layout/user-menu/user-menu-drawer", async () => {
  const React = await import("react")
  return {
    UserMenuDrawer: (props: Record<string, unknown>) => {
      h.drawerProps = props
      return React.createElement("div", { "data-testid": "drawer-menu" }, "drawer")
    },
  }
})

vi.mock("@/features/chat/components/layout/user-menu/user-menu-dropdown", async () => {
  const React = await import("react")
  return {
    UserMenuDropdown: (props: Record<string, unknown>) => {
      h.dropdownProps = props
      return React.createElement("div", { "data-testid": "dropdown-menu" }, "dropdown")
    },
  }
})

import { UserMenu } from "@/features/chat/components/layout/user-menu/user-menu"

function fakeMenu(over: Partial<UseUserMenuReturn> = {}): UseUserMenuReturn {
  return {
    userName: "Ada Lovelace",
    userEmail: "ada@example.com",
    avatarAltName: "Ada",
    tooltipLabel: "Ada",
    initials: "AL",
    isAuthenticated: true,
    isDark: false,
    isMobile: false,
    drawerOpen: false,
    setDrawerOpen: vi.fn(),
    showUpgrade: true,
    logoutPending: false,
    toggleTheme: vi.fn(),
    themeToggleLabel: "Dark mode",
    signOut: vi.fn(),
    signOutFromDrawer: vi.fn(),
    selectUpgrade: vi.fn(),
    selectUpgradeFromDrawer: vi.fn(),
    goToSettings: vi.fn(),
    goToLogin: vi.fn(),
    goToSettingsFromDrawer: vi.fn(),
    goToLoginFromDrawer: vi.fn(),
    ...over,
  }
}

beforeEach(() => {
  h.menu = fakeMenu()
  h.hookOptions = null
  h.drawerProps = null
  h.dropdownProps = null
})

describe("UserMenu facade branch selection (hook mocked)", () => {
  it("mobile and expanded renders drawer; hook receives onNavigate", () => {
    const onNavigate = vi.fn()
    h.menu = fakeMenu({ isMobile: true })
    render(<UserMenu onNavigate={onNavigate} />)
    expect(screen.getByTestId("drawer-menu")).toBeInTheDocument()
    expect(h.hookOptions).toEqual({ onNavigate })
    expect(h.drawerProps?.menu).toBe(h.menu)
  })

  it("mobile but collapsed renders dropdown", () => {
    h.menu = fakeMenu({ isMobile: true })
    render(<UserMenu collapsed />)
    expect(screen.getByTestId("dropdown-menu")).toBeInTheDocument()
    expect(h.dropdownProps).toMatchObject({ collapsed: true, menu: h.menu })
  })

  it("desktop renders dropdown", () => {
    h.menu = fakeMenu({ isMobile: false })
    render(<UserMenu />)
    expect(screen.getByTestId("dropdown-menu")).toBeInTheDocument()
    expect(screen.queryByTestId("drawer-menu")).toBeNull()
  })
})
