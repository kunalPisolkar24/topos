import { act, renderHook, waitFor } from "@testing-library/react"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"

import { useAccountSection } from "@/features/settings/hooks/account/use-account-section"
import { useLinkOAuthAccount } from "@/features/settings/hooks/account/use-link-oauth-account"
import { useLinkedAccounts } from "@/features/settings/hooks/account/use-linked-accounts"
import { useLogout } from "@/features/settings/hooks/use-logout"
import { useMe } from "@/features/settings/hooks/use-me"
import { useProfileSection } from "@/features/settings/hooks/profile/use-profile-section"
import { useUpdateProfile } from "@/features/settings/hooks/profile/use-update-profile"
import { AuthedFetchError, gqlFetch } from "@/features/settings/services/query-fetcher"
import { createTestQueryClient, deferred, queryClientWrapper } from "@/__tests__/support/test-utils"

const mocks = vi.hoisted(() => ({
  gqlFetch: vi.fn(),
  signIn: vi.fn(async () => undefined),
  updateSession: vi.fn(async () => undefined),
  searchParams: new URLSearchParams(),
  assign: vi.fn(),
}))

vi.mock("@/features/settings/services/query-fetcher", () => ({
  gqlFetch: mocks.gqlFetch,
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

vi.mock("next-auth/react", () => ({
  signIn: mocks.signIn,
  signOut: mocks.signIn,
  useSession: () => ({ update: mocks.updateSession }),
}))

vi.mock("next/navigation", () => ({
  useSearchParams: () => mocks.searchParams,
}))

const fetchMock = vi.fn()
const originalLocation = window.location

function render<T>(hook: () => T, client = createTestQueryClient()) {
  return { client, ...renderHook(hook, { wrapper: queryClientWrapper(client) }) }
}

const profile = {
  id: "u1",
  name: "Ada Lovelace",
  firstName: "Ada",
  lastName: "Lovelace",
  email: "ada@example.com",
  image: null,
  createdAt: null,
  emailVerified: false,
}

const userWire = {
  id: "u1",
  email: "ada@example.com",
  username: "ada",
  name: "Ada Lovelace",
  firstName: "Ada",
  lastName: "Lovelace",
  avatarUrl: null,
  emailVerified: false,
  createdAt: null,
}

beforeEach(() => {
  mocks.gqlFetch.mockReset()
  mocks.signIn.mockClear()
  mocks.updateSession.mockClear()
  mocks.searchParams = new URLSearchParams()
  vi.stubGlobal("fetch", fetchMock)
  fetchMock.mockReset()
})

afterEach(() => {
  vi.unstubAllGlobals()
  Object.defineProperty(window, "location", { value: originalLocation, configurable: true })
})

describe("useMe", () => {
  it("fetches by default and unwraps the user", async () => {
    mocks.gqlFetch.mockResolvedValue(userWire)
    const { result } = render(() => useMe())
    await waitFor(() => expect(result.current.data).toEqual(profile))
    expect(gqlFetch).toHaveBeenCalledWith(expect.stringContaining("query Me"), {}, expect.anything())
  })

  it("does not fetch when disabled", async () => {
    const { result } = render(() => useMe({ enabled: false }))
    expect(result.current.data).toBeUndefined()
    expect(mocks.gqlFetch).not.toHaveBeenCalled()
    mocks.gqlFetch.mockResolvedValue(userWire)
    await act(async () => {
      await result.current.refetch()
    })
    await waitFor(() => expect(result.current.data).toEqual(profile))
  })
})

describe("useLogout", () => {
  it("revokes, clears the cache and signs out locally on success", async () => {
    const gate = deferred<unknown>()
    mocks.gqlFetch.mockReturnValue(gate.promise)
    const client = createTestQueryClient()
    const removeSpy = vi.spyOn(client, "removeQueries")
    const { result } = render(() => useLogout(), client)

    act(() => result.current.logout())
    await waitFor(() => expect(result.current.isPending).toBe(true))
    await act(async () => gate.resolve(true))
    await waitFor(() => expect(result.current.isPending).toBe(false))
    expect(mocks.gqlFetch).toHaveBeenCalledWith(
      expect.stringContaining("mutation Logout"),
      {},
      client,
    )
    expect(removeSpy).toHaveBeenCalled()
    expect(mocks.signIn).toHaveBeenCalledWith({ callbackUrl: "/login" })
    expect(result.current.errorMessage).toBeNull()
  })

  it("still signs out locally when revocation fails, surfacing the logout error", async () => {
    mocks.gqlFetch.mockRejectedValue(new AuthedFetchError("Unable to load data", "internal"))
    const { result } = render(() => useLogout())
    act(() => result.current.logoutAll())
    await waitFor(() => expect(result.current.errorMessage).toBe("Unable to sign out. Please try again."))
    expect(mocks.gqlFetch).toHaveBeenCalledWith(
      expect.stringContaining("mutation LogoutAll"),
      {},
      expect.anything(),
    )
    expect(mocks.signIn).toHaveBeenCalled()
  })

  it("treats an already-gone unauthenticated session as a clean local sign-out", async () => {
    mocks.gqlFetch.mockRejectedValue(new AuthedFetchError("Unable to load data", "unauthenticated"))
    const { result } = render(() => useLogout())
    act(() => result.current.logout())
    await waitFor(() => expect(mocks.signIn).toHaveBeenCalled())
    expect(result.current.errorMessage).toBeNull()
  })

  it("signs out locally even when the revoke fetch rejects", async () => {
    mocks.gqlFetch.mockRejectedValue(new TypeError("fetch failed"))
    const { result } = render(() => useLogout())
    act(() => result.current.logout())
    await waitFor(() => expect(result.current.errorMessage).toBe("fetch failed"))
    expect(mocks.signIn).toHaveBeenCalled()
  })
})

describe("useUpdateProfile", () => {
  const values = { firstName: "Grace", lastName: "Hopper" }

  it("patches, caches the returned user and updates the auth session", async () => {
    const updated = { ...profile, ...values, name: "Grace Hopper" }
    mocks.gqlFetch.mockResolvedValue({ ...userWire, ...values, name: "Grace Hopper" })
    const client = createTestQueryClient()
    const { result } = render(() => useUpdateProfile(), client)

    act(() => result.current.updateProfile(values))
    await waitFor(() => expect(mocks.updateSession).toHaveBeenCalledWith({ name: "Grace Hopper" }))
    expect(gqlFetch).toHaveBeenCalledWith(
      expect.stringContaining("mutation UpdateProfile"),
      { input: values },
      client,
    )
    expect(client.getQueryData(["me"])).toEqual(updated)
    expect(result.current.errorMessage).toBeNull()
  })

  it("maps invalid_argument errors and resets", async () => {
    mocks.gqlFetch.mockRejectedValue(new AuthedFetchError("Unable to load data", "invalid_argument"))
    const { result } = render(() => useUpdateProfile())
    act(() => result.current.updateProfile(values))
    await waitFor(() =>
      expect(result.current.errorMessage).toBe("Please check your first and last name and try again."),
    )
    act(() => result.current.reset())
    await waitFor(() => expect(result.current.errorMessage).toBeNull())
  })

  it("maps other failures generically", async () => {
    mocks.gqlFetch.mockRejectedValue(new Error("boom"))
    const { result } = render(() => useUpdateProfile())
    act(() => result.current.updateProfile(values))
    await waitFor(() => expect(result.current.errorMessage).toBe("Unable to save your profile. Please try again."))
  })
})

describe("useProfileSection", () => {
  it("walks editing -> save success (closes) and cancel (resets)", async () => {
    mocks.gqlFetch.mockResolvedValue(userWire)
    const { result } = render(() => useProfileSection())
    await waitFor(() => expect(result.current.user).toEqual(profile))
    expect(result.current.isEditing).toBe(false)

    act(() => result.current.onStartEditing())
    expect(result.current.isEditing).toBe(true)

    mocks.gqlFetch.mockResolvedValue({ ...userWire, firstName: "Grace", name: "Grace Lovelace" })
    act(() => result.current.onSave({ firstName: "Grace", lastName: "Lovelace" }))
    await waitFor(() => expect(result.current.isEditing).toBe(false))
    expect(result.current.user).toMatchObject({ firstName: "Grace" })

    act(() => result.current.onStartEditing())
    mocks.gqlFetch.mockRejectedValue(new Error("boom"))
    act(() => result.current.onSave({ firstName: "X", lastName: "Y" }))
    await waitFor(() => expect(result.current.errorMessage).not.toBeNull())
    expect(result.current.isEditing).toBe(true)

    act(() => result.current.onCancelEditing())
    expect(result.current.isEditing).toBe(false)
    expect(result.current.errorMessage).toBeNull()
  })
})

describe("useLinkedAccounts + useLinkOAuthAccount", () => {
  it("loads accounts and refetches", async () => {
    mocks.gqlFetch.mockResolvedValue([{ provider: "GOOGLE", providerEmail: "g@x", connectedAt: null }])
    const { result } = render(() => useLinkedAccounts())
    await waitFor(() =>
      expect(result.current.accounts).toEqual([
        { provider: "google", providerEmail: "g@x", connectedAt: null },
      ]),
    )

    mocks.gqlFetch.mockResolvedValue([])
    act(() => result.current.refetch())
    await waitFor(() => expect(mocks.gqlFetch).toHaveBeenCalledTimes(2))
    await waitFor(() => expect(result.current.accounts).toEqual([]))
  })

  it("link() navigates full-page to the link endpoint with the provider", () => {
    Object.defineProperty(window, "location", {
      value: { origin: "http://localhost:3000", assign: mocks.assign },
      configurable: true,
    })
    const { result } = renderHook(() => useLinkOAuthAccount())
    act(() => result.current.link("github"))
    expect(result.current.connectingProvider).toBe("github")
    const target = mocks.assign.mock.calls[0]?.[0] as URL
    expect(target.href).toBe("http://localhost:3000/api/linked-accounts/link?provider=github")
  })
})

describe("useAccountSection", () => {
  it("captures link_error once on mount and maps it to copy", async () => {
    mocks.searchParams = new URLSearchParams("link_error=provider_linked&provider=google")
    const { result, rerender } = render(() => useAccountSection())
    expect(result.current.linkError).toBe("This social account is already linked to another account.")

    mocks.searchParams = new URLSearchParams()
    rerender()
    expect(result.current.linkError).toBe("This social account is already linked to another account.")
  })

  it("has no link error without the param and wires sign-out-all", async () => {
    mocks.gqlFetch.mockResolvedValue(true)
    const { result } = render(() => useAccountSection())
    expect(result.current.linkError).toBeNull()

    act(() => result.current.onSignOutAll())
    await waitFor(() => expect(mocks.signIn).toHaveBeenCalled())
    expect(mocks.gqlFetch).toHaveBeenCalledWith(
      expect.stringContaining("mutation LogoutAll"),
      {},
      expect.anything(),
    )
  })
})
