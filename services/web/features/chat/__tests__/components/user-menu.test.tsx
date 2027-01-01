import { createRef } from "react"
import { render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { beforeEach, describe, expect, it, vi } from "vitest"

import { TooltipProvider } from "@/components/ui/tooltip"
import type { UseUserMenuReturn } from "@/features/chat/hooks/layout/user-menu/interfaces"

const h = vi.hoisted(() => ({
  drawerProps: null as Record<string, unknown> | null,
  menu: null as unknown as UseUserMenuReturn,
  hookOptions: null as unknown,
}))

vi.mock("@/components/ui/dropdown-menu", async () => {
  const React = await import("react")
  const passthrough = (tag: string) => {
    function Passthrough(props: Record<string, unknown>) {
      const { children, ...rest } = props
      const domProps: Record<string, unknown> = {}
      for (const [k, v] of Object.entries(rest)) {
        if (!["align", "side", "sideOffset"].includes(k)) domProps[k] = v
      }
      return React.createElement(tag, domProps, children as React.ReactNode)
    }
    Passthrough.displayName = `Passthrough(${tag})`
    return Passthrough
  }
  return {
    DropdownMenu: ({ children }: { children: React.ReactNode }) =>
      React.createElement(React.Fragment, null, children),
    DropdownMenuTrigger: ({ children }: { children: React.ReactNode }) =>
      React.createElement(React.Fragment, null, children),
    DropdownMenuContent: passthrough("div"),
    DropdownMenuLabel: passthrough("div"),
    DropdownMenuSeparator: () => React.createElement("hr"),
    DropdownMenuItem: (props: Record<string, unknown>) =>
      React.createElement(
        "button",
        {
          type: "button",
          disabled: props.disabled as boolean | undefined,
          onClick: () => (props.onSelect as (() => void) | undefined)?.(),
        },
        props.children as React.ReactNode,
      ),
  }
})

vi.mock("@/components/ui/drawer", async () => {
  const React = await import("react")
  const { passthroughFactory, renderChildMock } = await import("@/__tests__/support/mock-factories")
  const passthrough = passthroughFactory()
  return {
    Drawer: (props: Record<string, unknown>) => {
      h.drawerProps = props
      return React.createElement(React.Fragment, null, props.children as React.ReactNode)
    },
    DrawerTrigger: renderChildMock,
    DrawerContent: passthrough("div"),
    DrawerHeader: passthrough("div"),
    DrawerTitle: passthrough("h2"),
    DrawerDescription: passthrough("p"),
  }
})

import { DrawerMenuRow } from "@/features/chat/components/layout/user-menu/drawer-menu-row"
import { UpgradePlanMenuItem } from "@/features/chat/components/layout/user-menu/upgrade-plan-menu-item"
import { UserMenuDrawer } from "@/features/chat/components/layout/user-menu/user-menu-drawer"
import { UserMenuDropdown } from "@/features/chat/components/layout/user-menu/user-menu-dropdown"
import { UserMenuIdentity } from "@/features/chat/components/layout/user-menu/user-menu-identity"
import { UserMenuTrigger } from "@/features/chat/components/layout/user-menu/user-menu-trigger"

function fakeMenu(over: Partial<UseUserMenuReturn> = {}): UseUserMenuReturn {
  return {
    userName: "Ada Lovelace",
    userEmail: "ada@example.com",
    userImage: "https://example.com/ada.png",
    avatarAltName: "Ada Lovelace avatar",
    tooltipLabel: "Ada Lovelace",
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
  h.drawerProps = null
  h.hookOptions = null
})

describe("UserMenuTrigger / Identity", () => {
  it("collapsed auth trigger shows initials fallback and account aria-label without name/email", () => {
    render(
      <UserMenuTrigger
        collapsed
        isAuthenticated
        userName="Ada Lovelace"
        userEmail="ada@example.com"
        avatarAltName="Ada avatar"
        initials="AL"
      />,
    )
    const button = screen.getByRole("button", { name: "Open account menu" })
    expect(button).toBeInTheDocument()
    expect(screen.getByText("AL")).toBeInTheDocument()
    expect(screen.queryByText("ada@example.com")).toBeNull()
  })

  it("expanded trigger shows name/email, sign-in label when unauthenticated, forwards ref", () => {
    const ref = createRef<HTMLButtonElement>()
    render(
      <UserMenuTrigger
        ref={ref}
        collapsed={false}
        isAuthenticated={false}
        userName="Guest User"
        userEmail="guest@example.com"
        avatarAltName="Guest"
        initials="GU"
      />,
    )
    const button = screen.getByRole("button", { name: "Sign in" })
    expect(ref.current).toBe(button)
    expect(screen.getByText("Guest User")).toBeInTheDocument()
    expect(screen.getByText("guest@example.com")).toBeInTheDocument()
  })

  it("identity renders name and email lines", () => {
    render(<UserMenuIdentity userName="Ada Lovelace" userEmail="ada@example.com" />)
    expect(screen.getByText("Ada Lovelace")).toBeInTheDocument()
    expect(screen.getByText("ada@example.com")).toBeInTheDocument()
  })
})

describe("DrawerMenuRow and UpgradePlanMenuItem", () => {
  it("row click and disabled wiring", async () => {
    const onClick = vi.fn()
    const { rerender } = render(<DrawerMenuRow onClick={onClick}>Row label</DrawerMenuRow>)
    await userEvent.click(screen.getByRole("button", { name: "Row label" }))
    expect(onClick).toHaveBeenCalledTimes(1)
    rerender(
      <DrawerMenuRow onClick={onClick} disabled>
        Row label
      </DrawerMenuRow>,
    )
    expect(screen.getByRole("button", { name: "Row label" })).toBeDisabled()
  })

  it("upgrade item hidden renders nothing; drawer and dropdown presentations wire select", async () => {
    const onSelect = vi.fn()
    const { container, rerender } = render(
      <UpgradePlanMenuItem presentation="drawer" visible={false} onSelect={onSelect} />,
    )
    expect(container).toBeEmptyDOMElement()
    rerender(<UpgradePlanMenuItem presentation="drawer" visible onSelect={onSelect} />)
    await userEvent.click(screen.getByRole("button", { name: /Upgrade Plan/ }))
    expect(onSelect).toHaveBeenCalledTimes(1)
    rerender(<UpgradePlanMenuItem presentation="dropdown" visible onSelect={onSelect} />)
    await userEvent.click(screen.getByRole("button", { name: /Upgrade Plan/ }))
    expect(onSelect).toHaveBeenCalledTimes(2)
  })
})

describe("UserMenuDropdown presentational", () => {
  it("authenticated: identity, settings, upgrade, theme, sign-out all wired", async () => {
    const menu = fakeMenu({ isDark: true, themeToggleLabel: "Light mode" })
    h.menu = menu
    render(
      <TooltipProvider>
        <UserMenuDropdown menu={menu} collapsed={false} />
      </TooltipProvider>,
    )
    expect(screen.getAllByText("Ada Lovelace").length).toBeGreaterThan(0)
    await userEvent.click(screen.getByRole("button", { name: /Settings/ }))
    expect(menu.goToSettings).toHaveBeenCalledTimes(1)
    await userEvent.click(screen.getByRole("button", { name: /Upgrade Plan/ }))
    expect(menu.selectUpgrade).toHaveBeenCalledTimes(1)
    await userEvent.click(screen.getByRole("button", { name: /Light mode/ }))
    expect(menu.toggleTheme).toHaveBeenCalledTimes(1)
    await userEvent.click(screen.getByRole("button", { name: /Sign out/ }))
    expect(menu.signOut).toHaveBeenCalledTimes(1)
  })

  it("unauthenticated: sign-in item only (no settings/sign-out), upgrade hidden", async () => {
    const menu = fakeMenu({ isAuthenticated: false, showUpgrade: false, userName: "Welcome" })
    render(<UserMenuDropdown menu={menu} collapsed={false} />)
    const signInButtons = screen.getAllByRole("button", { name: /Sign in/ })
    await userEvent.click(signInButtons[signInButtons.length - 1])
    expect(menu.goToLogin).toHaveBeenCalledTimes(1)
    expect(screen.queryByRole("button", { name: /Settings/ })).toBeNull()
    expect(screen.queryByRole("button", { name: /Sign out/ })).toBeNull()
    expect(screen.queryByRole("button", { name: /Upgrade Plan/ })).toBeNull()
  })

  it("collapsed wraps trigger in tooltip; logout pending disables sign-out item", () => {
    const menu = fakeMenu({ logoutPending: true })
    render(
      <TooltipProvider>
        <UserMenuDropdown menu={menu} collapsed />
      </TooltipProvider>,
    )
    expect(screen.getByRole("button", { name: "Open account menu" })).toBeInTheDocument()
    expect(screen.getByRole("button", { name: /Sign out/ })).toBeDisabled()
  })
})

describe("UserMenuDrawer presentational", () => {
  it("authenticated drawer: header identity, settings/upgrade/theme/sign-out wired, open props captured", async () => {
    const menu = fakeMenu({ drawerOpen: true })
    render(<UserMenuDrawer menu={menu} />)
    expect(h.drawerProps?.open).toBe(true)
    expect(h.drawerProps?.onOpenChange).toBe(menu.setDrawerOpen)
    expect(screen.getAllByText("Ada Lovelace").length).toBeGreaterThan(0)
    await userEvent.click(screen.getByRole("button", { name: /Settings/ }))
    expect(menu.goToSettingsFromDrawer).toHaveBeenCalledTimes(1)
    await userEvent.click(screen.getByRole("button", { name: /Upgrade Plan/ }))
    expect(menu.selectUpgradeFromDrawer).toHaveBeenCalledTimes(1)
    await userEvent.click(screen.getByRole("button", { name: /Dark mode/ }))
    expect(menu.toggleTheme).toHaveBeenCalledTimes(1)
    await userEvent.click(screen.getByRole("button", { name: /Sign out/ }))
    expect(menu.signOutFromDrawer).toHaveBeenCalledTimes(1)
  })

  it("unauthenticated drawer: sign-in row instead of settings/sign-out; pending sign-out disabled", async () => {
    const menu = fakeMenu({ isAuthenticated: false })
    const { rerender } = render(<UserMenuDrawer menu={menu} />)
    const signInButtons = screen.getAllByRole("button", { name: /Sign in/ })
    await userEvent.click(signInButtons[signInButtons.length - 1])
    expect(menu.goToLoginFromDrawer).toHaveBeenCalledTimes(1)
    expect(screen.queryByRole("button", { name: /Sign out/ })).toBeNull()

    rerender(<UserMenuDrawer menu={fakeMenu({ logoutPending: true })} />)
    expect(screen.getByRole("button", { name: /Sign out/ })).toBeDisabled()
  })
})
