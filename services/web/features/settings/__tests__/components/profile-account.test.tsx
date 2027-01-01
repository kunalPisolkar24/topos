import { act } from "react"
import { fireEvent, render, screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { GoogleIcon } from "@hugeicons/core-free-icons"
import { beforeEach, describe, expect, it, vi } from "vitest"

const h = vi.hoisted(() => ({
  isMobile: false,
  dialogProps: null as Record<string, unknown> | null,
  drawerProps: null as Record<string, unknown> | null,
  alertProps: null as Record<string, unknown> | null,
  profileSection: {
    user: null as unknown,
    isPending: false,
    error: null as Error | null,
    refetch: vi.fn(),
    isFetching: false,
    isEditing: false,
    isSaving: false,
    errorMessage: null as string | null,
    onSave: vi.fn(),
    onStartEditing: vi.fn(),
    onCancelEditing: vi.fn(),
  },
  me: {
    data: null as unknown,
    isPending: false,
    error: null as Error | null,
    refetch: vi.fn(),
    isFetching: false,
  },
  linked: {
    accounts: [] as never[],
    isPending: false,
    error: null as Error | null,
    refetch: vi.fn(),
    isRefetching: false,
    connectingProvider: null as string | null,
    link: vi.fn(),
  },
  accountSection: {
    linkError: null as string | null,
    onSignOutAll: vi.fn(),
    isSigningOutAll: false,
    signOutAllErrorMessage: null as string | null,
  },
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

vi.mock("@/features/settings/hooks/profile/use-profile-section", () => ({
  useProfileSection: () => h.profileSection,
}))
vi.mock("@/features/settings/hooks/use-me", () => ({ useMe: () => h.me }))
vi.mock("@/features/settings/hooks/account/use-linked-accounts", () => ({
  useLinkedAccounts: () => h.linked,
}))
vi.mock("@/features/settings/hooks/account/use-account-section", () => ({
  useAccountSection: () => h.accountSection,
}))
vi.mock("@/features/settings/hooks/sessions/use-session-list", () => ({
  useSessionList: () => h.sessionList,
}))

vi.mock("@/components/ui/dialog", async () => {
  const React = await import("react")
  const { passthroughFactory } = await import("@/__tests__/support/mock-factories")
  const passthrough = passthroughFactory()
  return {
    Dialog: (props: Record<string, unknown>) => {
      h.dialogProps = props
      return React.createElement(React.Fragment, null, props.children as React.ReactNode)
    },
    DialogContent: passthrough("div"),
    DialogHeader: passthrough("div"),
    DialogFooter: passthrough("div"),
    DialogTitle: passthrough("h2"),
    DialogDescription: passthrough("p"),
  }
})

vi.mock("@/components/ui/drawer", async () => {
  const React = await import("react")
  const { drawerCloseMock, passthroughFactory } = await import("@/__tests__/support/mock-factories")
  const passthrough = passthroughFactory()
  return {
    Drawer: (props: Record<string, unknown>) => {
      h.drawerProps = props
      return React.createElement(React.Fragment, null, props.children as React.ReactNode)
    },
    DrawerContent: passthrough("div"),
    DrawerHeader: passthrough("div"),
    DrawerFooter: passthrough("div"),
    DrawerTitle: passthrough("h2"),
    DrawerDescription: passthrough("p"),
    DrawerClose: drawerCloseMock,
  }
})

vi.mock("@/components/ui/alert-dialog", async () => {
  const React = await import("react")
  const { passthroughFactory, renderChildMock } = await import("@/__tests__/support/mock-factories")
  const passthrough = passthroughFactory()
  return {
    AlertDialog: (props: Record<string, unknown>) => {
      h.alertProps = props
      return React.createElement(React.Fragment, null, props.children as React.ReactNode)
    },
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

import { AccountDetails } from "@/features/settings/components/account/account-details"
import { AccountSection } from "@/features/settings/components/account/account-section"
import { LinkedAccountRow } from "@/features/settings/components/account/linked-account-row"
import { LinkedAccounts } from "@/features/settings/components/account/linked-accounts"
import { SettingsNav } from "@/features/settings/components/layout/settings-nav"
import { SettingsSection } from "@/features/settings/components/layout/settings-section"
import { ProfileDialog } from "@/features/settings/components/profile/profile-dialog"
import { ProfileForm } from "@/features/settings/components/profile/profile-form"
import { ProfileSection } from "@/features/settings/components/profile/profile-section"
import { ProfileSummary } from "@/features/settings/components/profile/profile-summary"
import type { UserProfile } from "@/features/settings/interfaces"
import { formatDate } from "@/features/settings/utils/format-date"

const user: UserProfile = {
  id: "u1",
  name: "Ada Lovelace",
  firstName: "Ada",
  lastName: "Lovelace",
  email: "ada@example.com",
  image: null,
  createdAt: "2024-03-05T12:00:00.000Z",
  emailVerified: true,
}

beforeEach(() => {
  h.isMobile = false
  h.dialogProps = null
  h.drawerProps = null
  h.alertProps = null
  h.profileSection = {
    user: null,
    isPending: false,
    error: null,
    refetch: vi.fn(),
    isFetching: false,
    isEditing: false,
    isSaving: false,
    errorMessage: null,
    onSave: vi.fn(),
    onStartEditing: vi.fn(),
    onCancelEditing: vi.fn(),
  }
  h.me = { data: null, isPending: false, error: null, refetch: vi.fn(), isFetching: false }
  h.linked = {
    accounts: [],
    isPending: false,
    error: null,
    refetch: vi.fn(),
    isRefetching: false,
    connectingProvider: null,
    link: vi.fn(),
  }
  h.accountSection = {
    linkError: null,
    onSignOutAll: vi.fn(),
    isSigningOutAll: false,
    signOutAllErrorMessage: null,
  }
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

describe("ProfileSummary", () => {
  it("verified badge, member-since date, and edit click", async () => {
    const onEdit = vi.fn()
    render(<ProfileSummary user={user} onEdit={onEdit} />)
    expect(screen.getByText("Ada Lovelace")).toBeInTheDocument()
    expect(screen.getByText("Email verified")).toBeInTheDocument()
    expect(screen.getByText(new RegExp(`Member since ${formatDate(user.createdAt)}`))).toBeInTheDocument()
    await userEvent.click(screen.getByRole("button", { name: "Edit profile" }))
    expect(onEdit).toHaveBeenCalledTimes(1)
  })

  it("unverified badge and no member-since when createdAt is null", () => {
    render(
      <ProfileSummary user={{ ...user, emailVerified: false, createdAt: null }} onEdit={vi.fn()} />,
    )
    expect(screen.getByText("Email not verified")).toBeInTheDocument()
    expect(screen.queryByText(/Member since/)).toBeNull()
  })
})

describe("ProfileForm", () => {
  const initials = { firstName: "Ada", lastName: "Lovelace" }

  it("edit then save submits values; cancel calls onCancel", async () => {
    const onSubmit = vi.fn()
    const onCancel = vi.fn()
    render(
      <ProfileForm
        initialValues={initials}
        onSubmit={onSubmit}
        onCancel={onCancel}
        isPending={false}
        errorMessage={null}
        isMobile={false}
      />,
    )
    const first = screen.getByLabelText("First name")
    await userEvent.clear(first)
    await userEvent.type(first, "Augusta")
    await userEvent.click(screen.getByRole("button", { name: /Save/ }))
    await waitFor(() =>
      expect(onSubmit).toHaveBeenCalledWith(
        { firstName: "Augusta", lastName: "Lovelace" },
        expect.anything(),
      ),
    )
    await userEvent.click(screen.getByRole("button", { name: "Cancel" }))
    expect(onCancel).toHaveBeenCalledTimes(1)
  })

  it("invalid empty first name blocks submit; error pill and pending states render", async () => {
    const onSubmit = vi.fn()
    const { rerender } = render(
      <ProfileForm
        initialValues={initials}
        onSubmit={onSubmit}
        onCancel={vi.fn()}
        isPending={false}
        errorMessage="save failed"
        isMobile={false}
      />,
    )
    expect(screen.getByText("save failed")).toBeInTheDocument()
    await userEvent.clear(screen.getByLabelText("First name"))
    fireEvent.blur(screen.getByLabelText("First name"))
    await userEvent.click(screen.getByRole("button", { name: /Save/ }))
    expect(onSubmit).not.toHaveBeenCalled()

    rerender(
      <ProfileForm
        initialValues={initials}
        onSubmit={onSubmit}
        onCancel={vi.fn()}
        isPending
        errorMessage={null}
        isMobile
      />,
    )
    expect(screen.getByLabelText("First name")).toBeDisabled()
    expect(screen.getByRole("button", { name: /Saving/ })).toBeDisabled()
    expect(screen.getByRole("button", { name: "Cancel" })).toBeDisabled()
  })
})

describe("ProfileDialog", () => {
  const initials = { firstName: "Ada", lastName: "Lovelace" }

  it("desktop: pending blocks open-change forwarding; cancel forwards close through the form", async () => {
    const onOpenChange = vi.fn()
    const { rerender } = render(
      <ProfileDialog
        open
        onOpenChange={onOpenChange}
        initialValues={initials}
        onSubmit={vi.fn()}
        isPending={false}
        errorMessage={null}
      />,
    )
    expect(screen.getByText("Edit profile")).toBeInTheDocument()
    await userEvent.click(screen.getByRole("button", { name: "Cancel" }))
    expect(onOpenChange).toHaveBeenCalledWith(false)
    onOpenChange.mockClear()
    const captured = h.dialogProps?.onOpenChange as (v: boolean) => void
    act(() => captured(false))
    expect(onOpenChange).toHaveBeenCalledWith(false)

    onOpenChange.mockClear()
    rerender(
      <ProfileDialog
        open
        onOpenChange={onOpenChange}
        initialValues={initials}
        onSubmit={vi.fn()}
        isPending
        errorMessage={null}
      />,
    )
    const capturedPending = h.dialogProps?.onOpenChange as (v: boolean) => void
    act(() => capturedPending(false))
    expect(onOpenChange).not.toHaveBeenCalled()
  })

  it("mobile renders drawer variant", () => {
    h.isMobile = true
    render(
      <ProfileDialog
        open
        onOpenChange={vi.fn()}
        initialValues={initials}
        onSubmit={vi.fn()}
        isPending={false}
        errorMessage={null}
      />,
    )
    expect(screen.getByText("Update your public account information.")).toBeInTheDocument()
    expect(h.drawerProps?.open).toBe(true)
  })
})

describe("ProfileSection states (hook mocked)", () => {
  it("pending shows loading status", () => {
    h.profileSection.isPending = true
    render(<ProfileSection />)
    expect(screen.getByRole("status")).toHaveTextContent("Loading profile...")
  })

  it("error shows retry pill wired to refetch", async () => {
    h.profileSection.error = new Error("down")
    render(<ProfileSection />)
    expect(screen.getByText("Unable to load profile.")).toBeInTheDocument()
    await userEvent.click(screen.getByRole("button", { name: "Try again" }))
    expect(h.profileSection.refetch).toHaveBeenCalledTimes(1)
  })

  it("missing user shows error pill too", () => {
    h.profileSection.user = null
    render(<ProfileSection />)
    expect(screen.getByText("Unable to load profile.")).toBeInTheDocument()
  })

  it("normal view renders summary; edit starts editing and dialog save calls onSave then cancel calls onCancelEditing", async () => {
    h.profileSection.user = user
    render(<ProfileSection />)
    expect(screen.getByText("Ada Lovelace")).toBeInTheDocument()
    expect(screen.getByText("AL")).toBeInTheDocument()
    await userEvent.click(screen.getByRole("button", { name: "Edit profile" }))
    expect(h.profileSection.onStartEditing).toHaveBeenCalledTimes(1)

    h.profileSection.isEditing = true
    const { rerender } = render(<ProfileSection />)
    rerender(<ProfileSection />)
    const first = screen.getByLabelText("First name")
    await userEvent.clear(first)
    await userEvent.type(first, "Augusta")
    await userEvent.click(screen.getByRole("button", { name: /Save/ }))
    await waitFor(() =>
      expect(h.profileSection.onSave).toHaveBeenCalledWith(
        { firstName: "Augusta", lastName: "Lovelace" },
        expect.anything(),
      ),
    )
    const dialogOnOpenChange = h.dialogProps?.onOpenChange as (v: boolean) => void
    act(() => dialogOnOpenChange(true))
    expect(h.profileSection.onCancelEditing).not.toHaveBeenCalled()
    act(() => dialogOnOpenChange(false))
    expect(h.profileSection.onCancelEditing).toHaveBeenCalledTimes(1)
  })
})

describe("layout pieces", () => {
  it("SettingsSection renders title/description/children", () => {
    render(
      <SettingsSection title="Sec title" description="Sec desc">
        <p>body</p>
      </SettingsSection>,
    )
    expect(screen.getByRole("heading", { name: "Sec title" })).toBeInTheDocument()
    expect(screen.getByText("Sec desc")).toBeInTheDocument()
    expect(screen.getByText("body")).toBeInTheDocument()
  })

  it("SettingsNav marks active and calls onChange for both orientations", async () => {
    const onChange = vi.fn()
    const { rerender } = render(<SettingsNav active="profile" onChange={onChange} />)
    expect(screen.getByRole("button", { name: /Profile/ })).toHaveAttribute("aria-current", "page")
    await userEvent.click(screen.getByRole("button", { name: /Billing/ }))
    expect(onChange).toHaveBeenCalledWith("billing")
    rerender(
      <SettingsNav active="account" onChange={onChange} orientation="horizontal" className="m-8" />,
    )
    expect(screen.getByRole("button", { name: /Account/ })).toHaveAttribute("aria-current", "page")
  })
})

describe("AccountDetails (useMe mocked)", () => {
  it("pending, error retry, verified with date", async () => {
    h.me = { ...h.me, isPending: true }
    const { rerender } = render(<AccountDetails />)
    expect(screen.getByRole("status")).toHaveTextContent("Loading account details...")
    h.me = { data: user, isPending: false, error: null, refetch: vi.fn(), isFetching: false } as never
    rerender(<AccountDetails />)
    expect(screen.getByText("ada@example.com")).toBeInTheDocument()
    expect(screen.getByText("Verified")).toBeInTheDocument()

    const refetch = vi.fn()
    h.me = { data: null, isPending: false, error: new Error("x"), refetch, isFetching: false } as never
    rerender(<AccountDetails />)
    expect(screen.getByText("Unable to load account details.")).toBeInTheDocument()
    await userEvent.click(screen.getByRole("button", { name: "Try again" }))
    expect(refetch).toHaveBeenCalledTimes(1)
  })

  it("unverified badge and em-dash fallback for missing date", () => {
    h.me = {
      data: { ...user, emailVerified: false, createdAt: null },
      isPending: false,
      error: null,
      refetch: vi.fn(),
      isFetching: false,
    } as never
    render(<AccountDetails />)
    expect(screen.getByText("Not verified")).toBeInTheDocument()
    expect(screen.getByText("—")).toBeInTheDocument()
  })
})

describe("LinkedAccountRow and LinkedAccounts", () => {
  it("connected row shows badge and dates; disconnected shows connect button wiring", async () => {
    const onConnect = vi.fn()
    const provider = { id: "google" as const, label: "Google", icon: GoogleIcon }
    const { rerender } = render(
      <LinkedAccountRow
        provider={provider}
        account={{ provider: "google", providerEmail: "ada@example.com", connectedAt: "2024-03-05T12:00:00.000Z" }}
        isConnecting={false}
        isAnyConnecting={false}
        onConnect={onConnect}
      />,
    )
    expect(screen.getAllByText("Connected").length).toBeGreaterThan(0)
    expect(screen.queryByRole("button", { name: /Connect/ })).toBeNull()

    rerender(
      <LinkedAccountRow provider={provider} isConnecting={false} isAnyConnecting={false} onConnect={onConnect} />,
    )
    expect(screen.getByText("Not connected.")).toBeInTheDocument()
    await userEvent.click(screen.getByRole("button", { name: "Connect" }))
    expect(onConnect).toHaveBeenCalledWith("google")

    rerender(
      <LinkedAccountRow provider={provider} isConnecting isAnyConnecting onConnect={onConnect} />,
    )
    expect(screen.getByRole("button", { name: /Connecting/ })).toBeDisabled()
  })

  it("connected with null connectedAt omits the date line", () => {
    render(
      <LinkedAccountRow
        provider={{ id: "github" as const, label: "GitHub", icon: GoogleIcon }}
        account={{ provider: "github", providerEmail: "ada@example.com", connectedAt: null }}
        isConnecting={false}
        isAnyConnecting={false}
        onConnect={vi.fn()}
      />,
    )
    expect(screen.getAllByText("Connected").length).toBeGreaterThan(0)
    expect(screen.queryByText(/Connected on|Connected 2024/)).toBeNull()
  })

  it("LinkedAccounts pending/error/normal states", async () => {
    h.linked.isPending = true
    const { rerender } = render(<LinkedAccounts />)
    expect(screen.getByRole("status")).toHaveTextContent("Loading linked accounts...")
    h.linked.isPending = false
    h.linked.error = new Error("down")
    rerender(<LinkedAccounts />)
    expect(screen.getByText("Unable to load linked accounts.")).toBeInTheDocument()
    await userEvent.click(screen.getByRole("button", { name: "Try again" }))
    expect(h.linked.refetch).toHaveBeenCalledTimes(1)

    h.linked.error = null
    h.linked.accounts = [
      { provider: "google", providerEmail: "ada@example.com", connectedAt: "2024-03-05T12:00:00.000Z" },
    ] as never
    rerender(<LinkedAccounts />)
    expect(screen.getByText("The provider account email must match your account email.")).toBeInTheDocument()
    expect(screen.getAllByText("Connected").length).toBeGreaterThan(0)
  })
})

describe("AccountSection composition (hooks mocked)", () => {
  it("link error banner shows above linked accounts; children render", () => {
    h.me = { data: user, isPending: false, error: null, refetch: vi.fn(), isFetching: false } as never
    h.accountSection.linkError = "linking failed earlier"
    render(<AccountSection />)
    expect(screen.getByText("linking failed earlier")).toBeInTheDocument()
    expect(screen.getByText("Active sessions")).toBeInTheDocument()
    expect(screen.getAllByRole("button", { name: "Sign out everywhere" }).length).toBeGreaterThan(0)
  })

  it("no link error hides the banner", () => {
    h.me = { data: user, isPending: false, error: null, refetch: vi.fn(), isFetching: false } as never
    render(<AccountSection />)
    expect(screen.queryByText("linking failed earlier")).toBeNull()
  })
})
