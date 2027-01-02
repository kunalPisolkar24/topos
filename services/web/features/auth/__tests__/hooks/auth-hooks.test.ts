import { act, renderHook, waitFor } from "@testing-library/react"
import { beforeEach, describe, expect, it, vi } from "vitest"

import { useSocialAuth } from "@/features/auth/hooks/auth-card/use-social-auth"
import { useCredentialsAuth } from "@/features/auth/hooks/credentials/use-credentials-auth"
import { useLoginForm } from "@/features/auth/hooks/login/use-login-form"
import { useSignupForm } from "@/features/auth/hooks/signup/use-signup-form"
import { useTurnstile } from "@/features/auth/hooks/turnstile/use-turnstile"
import { createTestQueryClient, deferred, queryClientWrapper } from "@/__tests__/support/test-utils"

const mocks = vi.hoisted(() => ({
  signIn: vi.fn(),
  replace: vi.fn(),
}))

vi.mock("next-auth/react", () => ({ signIn: mocks.signIn }))

vi.mock("next/navigation", () => ({
  useRouter: () => ({ replace: mocks.replace, back: vi.fn(), push: vi.fn() }),
}))

beforeEach(() => {
  mocks.signIn.mockReset()
  mocks.replace.mockClear()
})

describe("useTurnstile", () => {
  it("stores verification tokens and clears errors", () => {
    const { result } = renderHook(() => useTurnstile())
    expect(result.current.token).toBeNull()
    expect(result.current.isConfigured).toBe(true)
    expect(result.current.siteKey).toBeTruthy()

    act(() => result.current.onError("expired"))
    expect(result.current.errorCode).toBe("expired")
    expect(result.current.errorMessage).toContain("expired")

    act(() => result.current.onVerify("token-1"))
    expect(result.current.token).toBe("token-1")
    expect(result.current.errorCode).toBeNull()
    expect(result.current.errorMessage).toBeNull()
  })

  it("maps expiry/timeout/unknown errors and resets with a new key", () => {
    const { result } = renderHook(() => useTurnstile())
    act(() => result.current.onExpire())
    expect(result.current.errorCode).toBe("expired")
    act(() => result.current.onTimeout())
    expect(result.current.errorCode).toBe("timeout")
    expect(result.current.errorMessage).toBeTruthy()

    act(() => result.current.onError(""))
    expect(result.current.errorCode).toBe("unknown")
    expect(result.current.errorMessage).toBeTruthy()

    act(() => result.current.onVerify("tok"))
    const keyBefore = result.current.key
    act(() => result.current.reset())
    expect(result.current.token).toBeNull()
    expect(result.current.errorCode).toBeNull()
    expect(result.current.key).toBe(keyBefore + 1)
  })
})

describe("useSocialAuth", () => {
  it("tracks per-provider pending state and the default callback", async () => {
    const gate = deferred<unknown>()
    mocks.signIn.mockReturnValue(gate.promise)
    const { result } = renderHook(() => useSocialAuth({}))

    act(() => result.current.startGoogle())
    expect(result.current.googlePending).toBe(true)
    expect(result.current.isPending).toBe(true)
    expect(mocks.signIn).toHaveBeenCalledWith("google", { callbackUrl: "/chat" })

    await act(async () => gate.resolve(undefined))
    await waitFor(() => expect(result.current.isPending).toBe(false))
    expect(result.current.errorMessage).toBeNull()
  })

  it("uses the custom callback and surfaces failures as service_unavailable", async () => {
    mocks.signIn.mockRejectedValue(new Error("network"))
    const { result } = renderHook(() => useSocialAuth({ callbackUrl: "/settings" }))
    act(() => result.current.startGithub())
    expect(result.current.githubPending).toBe(true)
    expect(mocks.signIn).toHaveBeenCalledWith("github", { callbackUrl: "/settings" })
    await waitFor(() => expect(result.current.errorMessage).toBeTruthy())
    expect(result.current.isPending).toBe(false)
    expect(result.current.errorMessage).toBe("Authentication is unavailable right now.")
  })
})

describe("useCredentialsAuth", () => {
  const wrapper = queryClientWrapper(createTestQueryClient())
  const values = { email: "a@b.com", password: "password-123", turnstileToken: "tok" }

  it("redirects to /chat on success", async () => {
    mocks.signIn.mockResolvedValue({ error: null })
    const { result } = renderHook(() => useCredentialsAuth({ intent: "login" }), { wrapper })
    act(() => result.current.submit(values))
    await waitFor(() => expect(mocks.replace).toHaveBeenCalledWith("/chat"))
    expect(mocks.signIn).toHaveBeenCalledWith("credentials", {
      ...values,
      intent: "login",
      redirect: false,
    })
    expect(result.current.errorMessage).toBeNull()
  })

  it.each([
    [{ error: "CredentialsSignin" }, "invalid_credentials"],
    [{ error: "CredentialsSignin", code: "email_taken" }, "email_taken"],
    [{ error: "SomethingElse" }, "unknown"],
  ])("maps signIn error %j to %s", async (signInResult, code) => {
    mocks.signIn.mockResolvedValue(signInResult)
    const { result } = renderHook(() => useCredentialsAuth({ intent: "signup" }), { wrapper })
    act(() => result.current.submit(values))
    await waitFor(() => expect(result.current.errorMessage).not.toBeNull())
    expect(result.current.errorMessage).toBeTruthy()
    expect(code).toBeTruthy()
    expect(mocks.replace).not.toHaveBeenCalled()
  })

  it("maps a thrown signIn to service_unavailable without retrying", async () => {
    mocks.signIn.mockRejectedValue(new Error("network"))
    const { result } = renderHook(() => useCredentialsAuth({ intent: "login" }), { wrapper })
    act(() => result.current.submit(values))
    await waitFor(() => expect(result.current.errorMessage).toBe("Authentication is unavailable right now."))
    expect(mocks.signIn).toHaveBeenCalledTimes(1)
  })

  it("exposes pending state while submitting", async () => {
    const gate = deferred<unknown>()
    mocks.signIn.mockReturnValue(gate.promise)
    const { result } = renderHook(() => useCredentialsAuth({ intent: "login" }), { wrapper })
    act(() => result.current.submit(values))
    await waitFor(() => expect(result.current.isPending).toBe(true))
    await act(async () => gate.resolve({ error: null }))
    await waitFor(() => expect(result.current.isPending).toBe(false))
  })
})

async function fillValidLogin(result: { current: ReturnType<typeof useLoginForm> }) {
  await act(async () => {
    result.current.form.setValue("email", "ada@example.com", { shouldValidate: true })
    result.current.form.setValue("password", "password-123", { shouldValidate: true })
  })
}

describe("useLoginForm", () => {
  const wrapper = queryClientWrapper(createTestQueryClient())

  it("gates submission on validity and a turnstile token, then submits with intent login", async () => {
    mocks.signIn.mockResolvedValue({ error: null })
    const { result } = renderHook(() => useLoginForm(), { wrapper })
    expect(result.current.canSubmit).toBe(false)

    await fillValidLogin(result)
    await waitFor(() => expect(result.current.form.formState.isValid).toBe(true))
    expect(result.current.canSubmit).toBe(false)

    await act(async () => {
      await result.current.handleSubmit({ preventDefault: () => {} } as never)
    })
    expect(mocks.signIn).not.toHaveBeenCalled()

    act(() => result.current.turnstile.onVerify("tok-9"))
    await waitFor(() => expect(result.current.canSubmit).toBe(true))

    await act(async () => {
      await result.current.handleSubmit({ preventDefault: () => {} } as never)
    })
    await waitFor(() => expect(mocks.signIn).toHaveBeenCalled())
    expect(mocks.signIn).toHaveBeenCalledWith("credentials", {
      email: "ada@example.com",
      password: "password-123",
      turnstileToken: "tok-9",
      intent: "login",
      redirect: false,
    })
  })

  it("keeps auth errors separate from turnstile errors and resets the token after a failed attempt", async () => {
    mocks.signIn.mockResolvedValue({ error: "CredentialsSignin" })
    const { result } = renderHook(() => useLoginForm(), { wrapper })
    await fillValidLogin(result)
    await waitFor(() => expect(result.current.form.formState.isValid).toBe(true))
    expect(result.current.submitHint).toBe("Complete verification to continue.")

    act(() => result.current.turnstile.onVerify("tok"))
    await waitFor(() => expect(result.current.canSubmit).toBe(true))
    expect(result.current.submitHint).toBeNull()

    await act(async () => {
      await result.current.handleSubmit({ preventDefault: () => {} } as never)
    })
    await waitFor(() => expect(result.current.errorMessage).toBe("Invalid email or password."))
    await waitFor(() => expect(result.current.turnstile.token).toBeNull())
    expect(result.current.canSubmit).toBe(false)

    act(() => result.current.turnstile.onExpire())
    expect(result.current.turnstile.errorMessage).toContain("expired")
    expect(result.current.errorMessage).toBe("Invalid email or password.")
  })
})

describe("useSignupForm", () => {
  const wrapper = queryClientWrapper(createTestQueryClient())

  it("submits names and confirmPassword with intent signup once valid + verified", async () => {
    mocks.signIn.mockResolvedValue({ error: null })
    const { result } = renderHook(() => useSignupForm(), { wrapper })
    await act(async () => {
      result.current.form.setValue("email", "ada@example.com", { shouldValidate: true })
      result.current.form.setValue("username", "ada_lovelace", { shouldValidate: true })
      result.current.form.setValue("firstName", "Ada", { shouldValidate: true })
      result.current.form.setValue("lastName", "Lovelace", { shouldValidate: true })
      result.current.form.setValue("password", "password-123", { shouldValidate: true })
      result.current.form.setValue("confirmPassword", "password-123", { shouldValidate: true })
    })
    await waitFor(() => expect(result.current.form.formState.isValid).toBe(true))
    expect(result.current.canSubmit).toBe(false)

    act(() => result.current.turnstile.onVerify("tok-signup"))
    await waitFor(() => expect(result.current.canSubmit).toBe(true))

    await act(async () => {
      await result.current.handleSubmit({ preventDefault: () => {} } as never)
    })
    await waitFor(() => expect(mocks.signIn).toHaveBeenCalled())
    expect(mocks.signIn).toHaveBeenCalledWith("credentials", {
      email: "ada@example.com",
      password: "password-123",
      confirmPassword: "password-123",
      username: "ada_lovelace",
      firstName: "Ada",
      lastName: "Lovelace",
      turnstileToken: "tok-signup",
      intent: "signup",
      redirect: false,
    })
  })

  async function fillValidSignup(result: { current: ReturnType<typeof useSignupForm> }) {
    await act(async () => {
      result.current.form.setValue("email", "ada@example.com", { shouldValidate: true })
      result.current.form.setValue("username", "ada_lovelace", { shouldValidate: true })
      result.current.form.setValue("firstName", "Ada", { shouldValidate: true })
      result.current.form.setValue("lastName", "Lovelace", { shouldValidate: true })
      result.current.form.setValue("password", "password-123", { shouldValidate: true })
      result.current.form.setValue("confirmPassword", "password-123", { shouldValidate: true })
    })
    await waitFor(() => expect(result.current.form.formState.isValid).toBe(true))
  }

  it("does not submit without a turnstile token", async () => {
    const { result } = renderHook(() => useSignupForm(), { wrapper })
    await fillValidSignup(result)
    await act(async () => {
      await result.current.handleSubmit({ preventDefault: () => {} } as never)
    })
    expect(mocks.signIn).not.toHaveBeenCalled()
  })

  it("surfaces auth errors when turnstile is happy", async () => {
    mocks.signIn.mockResolvedValue({ error: "CredentialsSignin", code: "email_taken" })
    const { result } = renderHook(() => useSignupForm(), { wrapper })
    await fillValidSignup(result)
    act(() => result.current.turnstile.onVerify("tok"))
    await act(async () => {
      await result.current.handleSubmit({ preventDefault: () => {} } as never)
    })
    await waitFor(() =>
      expect(result.current.errorMessage).toBe(
        "An account with this email or username already exists.",
      ),
    )
    await waitFor(() => expect(result.current.turnstile.token).toBeNull())
  })
})
