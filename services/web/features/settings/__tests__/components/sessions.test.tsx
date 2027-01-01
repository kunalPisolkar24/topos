import { render, screen } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { beforeEach, describe, expect, it, vi } from "vitest"

const h = vi.hoisted(() => ({
  isMobile: false,
  sessionList: {
    sessions: [] as never[],
    isPending: false,
    error: null as Error | null,
    refetch: vi.fn(),
    isRefetching: false,
    revoke: vi.fn(),
    revokingId: null as string | null,
    revokeError: false,
    signOutCurrent: vi.fn(),
    isSigningOut: false,
    logoutErrorMessage: null as string | null,
  },
}))

vi.mock("@/hooks/use-mobile", () => ({ useIsMobile: () => h.isMobile }))

vi.mock("@/features/settings/hooks/sessions/use-session-list", () => ({
  useSessionList: () => h.sessionList,
}))

vi.mock("@/components/ui/alert-dialog", async () => {
  const React = await import("react")
  const { passthroughFactory, renderChildMock } = await import("@/__tests__/support/mock-factories")
  const passthrough = passthroughFactory()
  return {
    AlertDialog: ({ children }: { children: React.ReactNode }) =>
      React.createElement(React.Fragment, null, children),
    AlertDialogTrigger: renderChildMock,
    AlertDialogContent: passthrough("div"),
    AlertDialogHeader: passthrough("div"),
    AlertDialogFooter: passthrough("div"),
    AlertDialogTitle: passthrough("h2"),
    AlertDialogDescription: passthrough("p"),
    AlertDialogAction: (props: Record<string, unknown>) => {
      const { children, ...rawRest } = props
      const rest: Record<string, unknown> = {}
      for (const [k, v] of Object.entries(rawRest)) {
        if (!["variant"].includes(k)) rest[k] = v
      }
      return React.createElement("button", rest, children as React.ReactNode)
    },
    AlertDialogCancel: passthrough("button"),
  }
})

vi.mock("@/components/ui/drawer", async () => {
  const React = await import("react")
  const { drawerCloseMock, passthroughFactory, renderChildMock } = await import("@/__tests__/support/mock-factories")
  const passthrough = passthroughFactory()
  return {
    Drawer: ({ children }: { children: React.ReactNode }) =>
      React.createElement(React.Fragment, null, children),
    DrawerTrigger: renderChildMock,
    DrawerContent: passthrough("div"),
    DrawerHeader: passthrough("div"),
    DrawerFooter: passthrough("div"),
    DrawerTitle: passthrough("h2"),
    DrawerDescription: passthrough("p"),
    DrawerClose: drawerCloseMock,
  }
})

import { SessionList } from "@/features/settings/components/sessions/session-list"
import { SessionRow } from "@/features/settings/components/sessions/session-row"
import { SignOutControls } from "@/features/settings/components/sessions/sign-out-controls"
import type { UserSession } from "@/features/settings/interfaces"
import { deviceLabel } from "@/features/settings/utils/sessions/device-label"
import { formatDateTime } from "@/features/settings/utils/format-date"

function makeSession(over: Partial<UserSession> = {}): UserSession {
  return {
    id: "s1",
    createdAt: "2026-01-01T00:00:00.000Z",
    lastSeenAt: "2026-01-02T10:30:00.000Z",
    expiresAt: "2026-02-01T00:00:00.000Z",
    ipAddress: "203.0.113.7",
    browser: "Firefox",
    browserVersion: "140",
    os: "Linux",
    deviceType: "desktop",
    countryCode: "IN",
    city: "Pune",
    current: false,
    ...over,
  }
}

beforeEach(() => {
  h.isMobile = false
  h.sessionList = {
    sessions: [],
    isPending: false,
    error: null,
    refetch: vi.fn(),
    isRefetching: false,
    revoke: vi.fn(),
    revokingId: null,
    revokeError: false,
    signOutCurrent: vi.fn(),
    isSigningOut: false,
    logoutErrorMessage: null,
  }
})

describe("SessionRow", () => {
  it("other session: device/location/last-seen rendered, revoke flow confirms via dialog action", async () => {
    const session = makeSession()
    const onRevoke = vi.fn()
    render(
      <SessionRow
        session={session}
        onRevoke={onRevoke}
        isRevoking={false}
        onSignOut={vi.fn()}
        isSigningOut={false}
      />,
    )
    expect(screen.getByText(deviceLabel(session))).toBeInTheDocument()
    expect(screen.getByText(/Last seen/)).toBeInTheDocument()
    expect(screen.getByText(new RegExp(`Expires ${formatDateTime(session.expiresAt)}`))).toBeInTheDocument()
    expect(screen.queryByText("Current")).toBeNull()

    await userEvent.click(screen.getByRole("button", { name: "Revoke" }))
    expect(screen.getByText("Revoke this session?")).toBeInTheDocument()
    await userEvent.click(screen.getByRole("button", { name: "Revoke session" }))
    expect(onRevoke).toHaveBeenCalledWith(session)
  })

  it("current session: Current badge and sign-out flow calls onSignOut", async () => {
    const session = makeSession({ current: true, deviceType: "Mobile" })
    const onSignOut = vi.fn()
    render(
      <SessionRow
        session={session}
        onRevoke={vi.fn()}
        isRevoking={false}
        onSignOut={onSignOut}
        isSigningOut={false}
      />,
    )
    expect(screen.getByText("Current")).toBeInTheDocument()
    await userEvent.click(screen.getAllByRole("button", { name: "Sign out" })[0])
    expect(screen.getByText("Sign out of this device?")).toBeInTheDocument()
    const signOutButtons = screen.getAllByRole("button", { name: "Sign out" })
    await userEvent.click(signOutButtons[signOutButtons.length - 1])
    expect(onSignOut).toHaveBeenCalledTimes(1)
  })

  it("revoking/signing-out pending disables the trigger buttons", () => {
    const { rerender } = render(
      <SessionRow
        session={makeSession()}
        onRevoke={vi.fn()}
        isRevoking
        onSignOut={vi.fn()}
        isSigningOut={false}
      />,
    )
    expect(screen.getByRole("button", { name: "Revoke" })).toBeDisabled()
    rerender(
      <SessionRow
        session={makeSession({ current: true })}
        onRevoke={vi.fn()}
        isRevoking={false}
        onSignOut={vi.fn()}
        isSigningOut
      />,
    )
    expect(screen.getByRole("button", { name: "Sign out" })).toBeDisabled()
  })

  it("tablet and unknown dates: last seen unknown fallback when dates missing", () => {
    render(
      <SessionRow
        session={makeSession({ deviceType: "tablet", lastSeenAt: null, expiresAt: null })}
        onRevoke={vi.fn()}
        isRevoking={false}
        onSignOut={vi.fn()}
        isSigningOut={false}
      />,
    )
    expect(screen.getByText("Last seen unknown")).toBeInTheDocument()
    expect(screen.queryByText(/Expires/)).toBeNull()
  })

  it("mobile drawer branch of confirm dialog used for revoke on small screens", async () => {
    h.isMobile = true
    const onRevoke = vi.fn()
    const session = makeSession()
    render(
      <SessionRow
        session={session}
        onRevoke={onRevoke}
        isRevoking={false}
        onSignOut={vi.fn()}
        isSigningOut={false}
      />,
    )
    await userEvent.click(screen.getByRole("button", { name: "Revoke" }))
    expect(screen.getByText("Revoke this session?")).toBeInTheDocument()
    await userEvent.click(screen.getByRole("button", { name: "Revoke session" }))
    expect(onRevoke).toHaveBeenCalledWith(session)
  })
})

describe("SignOutControls", () => {
  it("confirm action calls onSignOutAll; error message renders; pending disables trigger", async () => {
    const onSignOutAll = vi.fn()
    const { rerender } = render(
      <SignOutControls onSignOutAll={onSignOutAll} isPending={false} errorMessage="sign-out failed" />,
    )
    expect(screen.getByText("sign-out failed")).toBeInTheDocument()
    await userEvent.click(screen.getAllByRole("button", { name: "Sign out everywhere" })[0])
    expect(screen.getByText("Sign out everywhere?")).toBeInTheDocument()
    const actions = screen.getAllByRole("button", { name: "Sign out everywhere" })
    await userEvent.click(actions[actions.length - 1])
    expect(onSignOutAll).toHaveBeenCalledTimes(1)

    rerender(<SignOutControls onSignOutAll={onSignOutAll} isPending errorMessage={null} />)
    expect(screen.getAllByRole("button", { name: "Sign out everywhere" })[0]).toBeDisabled()
  })
})

describe("SessionList states (hook mocked)", () => {
  it("pending skeleton, error retry pill", async () => {
    h.sessionList.isPending = true
    const { rerender } = render(<SessionList />)
    expect(screen.getByRole("status")).toHaveTextContent("Loading sessions...")
    h.sessionList.isPending = false
    h.sessionList.error = new Error("down")
    rerender(<SessionList />)
    expect(screen.getByText("Unable to load sessions.")).toBeInTheDocument()
    await userEvent.click(screen.getByRole("button", { name: "Try again" }))
    expect(h.sessionList.refetch).toHaveBeenCalledTimes(1)
  })

  it("empty sessions message", () => {
    render(<SessionList />)
    expect(screen.getByText("No active sessions found.")).toBeInTheDocument()
  })

  it("list renders rows and surfaces revoke/logout errors below", async () => {
    const other = makeSession({ id: "s2" })
    const current = makeSession({ id: "s3", current: true })
    h.sessionList.sessions = [other, current] as never
    h.sessionList.revokeError = true
    h.sessionList.logoutErrorMessage = "logout blew up"
    render(<SessionList />)
    expect(screen.getByText("Unable to revoke that session. Please try again.")).toBeInTheDocument()
    expect(screen.getByText("logout blew up")).toBeInTheDocument()
    await userEvent.click(screen.getByRole("button", { name: "Revoke" }))
    await userEvent.click(screen.getByRole("button", { name: "Revoke session" }))
    expect(h.sessionList.revoke).toHaveBeenCalledWith(other)
  })
})
