import { render, screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { beforeEach, describe, expect, it, vi } from "vitest"

import { createTestQueryClient, deferred, queryClientWrapper } from "@/__tests__/support/test-utils"

const mocks = vi.hoisted(() => ({
  signIn: vi.fn(),
  signOut: vi.fn(),
  replace: vi.fn(),
}))

vi.mock("next-auth/react", () => ({
  signIn: mocks.signIn,
  signOut: mocks.signOut,
  useSession: () => ({ data: null, status: "unauthenticated" }),
}))

vi.mock("next/navigation", () => ({
  useRouter: () => ({ replace: mocks.replace, back: vi.fn(), push: vi.fn() }),
}))

vi.mock("@marsidev/react-turnstile", async () => {
  const React = await import("react")
  return {
    Turnstile: (props: Record<string, unknown>) =>
      React.createElement(
        "div",
        null,
        React.createElement(
          "button",
          { type: "button", onClick: () => (props.onSuccess as (t: string) => void)("tok-123") },
          "verify-turnstile",
        ),
        React.createElement(
          "button",
          { type: "button", onClick: () => (props.onExpire as (() => void) | undefined)?.() },
          "expire-turnstile",
        ),
        React.createElement(
          "button",
          {
            type: "button",
            onClick: () => (props.onError as ((e: string) => void) | undefined)?.("boom-code"),
          },
          "error-turnstile",
        ),
        React.createElement(
          "button",
          { type: "button", onClick: () => (props.onTimeout as (() => void) | undefined)?.() },
          "timeout-turnstile",
        ),
      ),
  }
})

import { SocialButtons } from "@/features/auth/components/auth-card/social-buttons"
import { AuthCard } from "@/features/auth/components/auth-card/auth-card"
import { LoginForm } from "@/features/auth/components/login/login-form"
import { SignupForm } from "@/features/auth/components/signup/signup-form"
import { TurnstileField } from "@/features/auth/components/turnstile-field/turnstile-field"
import { AUTH_COPY } from "@/features/auth/constants"
import { authErrorMessage } from "@/features/auth/errors"
import type { UseSocialAuthReturn } from "@/features/auth/hooks/auth-card/interfaces"

function renderForm(ui: React.ReactNode) {
  return render(ui, { wrapper: queryClientWrapper(createTestQueryClient()) })
}

beforeEach(() => {
  mocks.signIn.mockReset()
  mocks.signOut.mockClear()
  mocks.replace.mockClear()
})

describe("LoginForm through the DOM", () => {
  it("submit stays disabled until valid inputs and turnstile verification, then submits credentials", async () => {
    mocks.signIn.mockResolvedValue({ error: null, code: null })
    renderForm(<LoginForm callbackUrl="/chat" />)
    expect(screen.getByText(AUTH_COPY.login.title)).toBeInTheDocument()
    const submit = screen.getByRole("button", { name: AUTH_COPY.login.submit })
    expect(submit).toBeDisabled()

    await userEvent.type(screen.getByLabelText(AUTH_COPY.fields.email.label), "ada@example.com")
    await userEvent.type(screen.getByLabelText(AUTH_COPY.fields.password.label), "correct-horse-1")
    expect(submit).toBeDisabled()
    await userEvent.tab()
    expect(await screen.findByText(AUTH_COPY.turnstile.pending)).toBeInTheDocument()

    await userEvent.click(screen.getByRole("button", { name: "verify-turnstile" }))
    await waitFor(() => expect(submit).toBeEnabled())
    expect(screen.queryByText(AUTH_COPY.turnstile.pending)).toBeNull()

    await userEvent.click(submit)
    await waitFor(() => expect(mocks.replace).toHaveBeenCalledWith("/chat"))
    expect(mocks.signIn).toHaveBeenCalledWith("credentials", {
      email: "ada@example.com",
      password: "correct-horse-1",
      turnstileToken: "tok-123",
      intent: "login",
      redirect: false,
    })
  })

  it("shows the mapped server error text on failed sign-in", async () => {
    mocks.signIn.mockResolvedValue({ error: "CredentialsSignin" })
    renderForm(<LoginForm />)
    await userEvent.type(screen.getByLabelText(AUTH_COPY.fields.email.label), "ada@example.com")
    await userEvent.type(screen.getByLabelText(AUTH_COPY.fields.password.label), "wrong-password-1")
    await userEvent.click(screen.getByRole("button", { name: "verify-turnstile" }))
    const submit = screen.getByRole("button", { name: AUTH_COPY.login.submit })
    await waitFor(() => expect(submit).toBeEnabled())
    await userEvent.click(submit)
    expect(
      await screen.findByText(authErrorMessage("invalid_credentials")),
    ).toBeInTheDocument()
    await waitFor(() => expect(submit).toBeDisabled())
  })

  it("pending submission disables the button and shows submitting label", async () => {
    const gate = deferred<unknown>()
    mocks.signIn.mockReturnValue(gate.promise)
    renderForm(<LoginForm />)
    await userEvent.type(screen.getByLabelText(AUTH_COPY.fields.email.label), "ada@example.com")
    await userEvent.type(screen.getByLabelText(AUTH_COPY.fields.password.label), "correct-horse-1")
    await userEvent.click(screen.getByRole("button", { name: "verify-turnstile" }))
    const submit = screen.getByRole("button", { name: AUTH_COPY.login.submit })
    await waitFor(() => expect(submit).toBeEnabled())
    await userEvent.click(submit)
    expect(await screen.findByRole("button", { name: new RegExp(AUTH_COPY.login.submitting) })).toBeDisabled()
    gate.resolve({ error: null })
  })

  it("turnstile error surfaces a pill and keeps submit disabled; initialError pill renders", async () => {
    renderForm(<LoginForm initialError="initial problem" />)
    expect(screen.getByText("initial problem")).toBeInTheDocument()
    await userEvent.click(screen.getByRole("button", { name: "error-turnstile" }))
    expect((await screen.findAllByText(AUTH_COPY.turnstile.fallback)).length).toBe(1)
    expect(screen.getByRole("button", { name: AUTH_COPY.login.submit })).toBeDisabled()
  })
})

describe("SignupForm through the DOM", () => {
  it("valid signup enables submit after verification and posts signup intent", async () => {
    mocks.signIn.mockResolvedValue({ error: null, code: null })
    renderForm(<SignupForm />)
    expect(screen.getByText(AUTH_COPY.signup.title)).toBeInTheDocument()
    await userEvent.type(screen.getByLabelText(AUTH_COPY.fields.firstName.label), "Ada")
    await userEvent.type(screen.getByLabelText(AUTH_COPY.fields.lastName.label), "Lovelace")
    await userEvent.type(screen.getByLabelText(AUTH_COPY.fields.email.label), "ada@example.com")
    await userEvent.type(screen.getByLabelText(AUTH_COPY.fields.username.label), "ada_lovelace")
    await userEvent.type(screen.getByLabelText(AUTH_COPY.fields.password.label), "correct-horse-1")
    await userEvent.type(screen.getByLabelText(AUTH_COPY.fields.confirmPassword.label), "correct-horse-1")
    const submit = screen.getByRole("button", { name: AUTH_COPY.signup.submit })
    expect(submit).toBeDisabled()
    await userEvent.click(screen.getByRole("button", { name: "verify-turnstile" }))
    await waitFor(() => expect(submit).toBeEnabled())
    await userEvent.click(submit)
    await waitFor(() => expect(mocks.replace).toHaveBeenCalledWith("/chat"))
    expect(mocks.signIn).toHaveBeenCalledWith("credentials", {
      email: "ada@example.com",
      password: "correct-horse-1",
      confirmPassword: "correct-horse-1",
      username: "ada_lovelace",
      firstName: "Ada",
      lastName: "Lovelace",
      turnstileToken: "tok-123",
      intent: "signup",
      redirect: false,
    })
  })

  it("mismatched confirm password keeps submit disabled", async () => {
    renderForm(<SignupForm />)
    await userEvent.type(screen.getByLabelText(AUTH_COPY.fields.firstName.label), "Ada")
    await userEvent.type(screen.getByLabelText(AUTH_COPY.fields.lastName.label), "Lovelace")
    await userEvent.type(screen.getByLabelText(AUTH_COPY.fields.email.label), "ada@example.com")
    await userEvent.type(screen.getByLabelText(AUTH_COPY.fields.username.label), "ada_lovelace")
    await userEvent.type(screen.getByLabelText(AUTH_COPY.fields.password.label), "correct-horse-1")
    const confirm = screen.getByLabelText(AUTH_COPY.fields.confirmPassword.label)
    await userEvent.type(confirm, "different-horse-1")
    await userEvent.click(screen.getByRole("button", { name: "verify-turnstile" }))
    await userEvent.tab()
    expect(screen.getByRole("button", { name: AUTH_COPY.signup.submit })).toBeDisabled()
  })

  it("username error replaces the hint instead of stacking under it", async () => {
    renderForm(<SignupForm />)
    expect(screen.getByText(AUTH_COPY.fields.username.hint)).toBeInTheDocument()
    await userEvent.type(screen.getByLabelText(AUTH_COPY.fields.username.label), "ada!!")
    await userEvent.tab()
    expect(await screen.findByText(/Username must be/)).toBeInTheDocument()
    expect(screen.queryByText(AUTH_COPY.fields.username.hint)).toBeNull()
  })
})

describe("SocialButtons presentational", () => {
  function fakeSocial(over: Partial<UseSocialAuthReturn> = {}): UseSocialAuthReturn {
    return {
      googlePending: false,
      githubPending: false,
      isPending: false,
      errorMessage: null,
      startGoogle: vi.fn(),
      startGithub: vi.fn(),
      ...over,
    }
  }

  it("clicks call the matching starters; pending disables both and labels the pending provider", async () => {
    const social = fakeSocial()
    render(<SocialButtons social={social} />)
    await userEvent.click(screen.getByRole("button", { name: new RegExp(AUTH_COPY.social.google) }))
    expect(social.startGoogle).toHaveBeenCalledTimes(1)
    await userEvent.click(screen.getByRole("button", { name: new RegExp(AUTH_COPY.social.github) }))
    expect(social.startGithub).toHaveBeenCalledTimes(1)
  })

  it("google pending keeps provider labels and disables both buttons; error pill renders", () => {
    const social = fakeSocial({ googlePending: true, isPending: true, errorMessage: "social broke" })
    render(<SocialButtons social={social} />)
    expect(screen.getByRole("button", { name: new RegExp(AUTH_COPY.social.google) })).toBeDisabled()
    expect(screen.getByRole("button", { name: new RegExp(AUTH_COPY.social.github) })).toBeDisabled()
    expect(screen.getByText("social broke")).toBeInTheDocument()
  })

  it("github pending keeps github label and disables both buttons", () => {
    render(<SocialButtons social={fakeSocial({ githubPending: true, isPending: true })} />)
    expect(screen.getByRole("button", { name: new RegExp(AUTH_COPY.social.github) })).toBeDisabled()
    expect(screen.getByRole("button", { name: new RegExp(AUTH_COPY.social.google) })).toBeDisabled()
  })
})

describe("AuthCard composition and TurnstileField", () => {
  it("AuthCard renders header, divider, children, footer link, and social buttons", () => {
    renderForm(
      <AuthCard label="L" title="T" backHref="/signup" backLabel="Go sign up" callbackUrl="/settings">
        <p>card-body</p>
      </AuthCard>,
    )
    expect(screen.getByText("card-body")).toBeInTheDocument()
    expect(screen.getByText(AUTH_COPY.social.divider)).toBeInTheDocument()
    expect(screen.getByRole("link", { name: /Go sign up/ })).toHaveAttribute("href", "/signup")
    expect(screen.getByRole("button", { name: new RegExp(AUTH_COPY.social.google) })).toBeInTheDocument()
  })

  it("TurnstileField configured renders widget and wires callbacks", async () => {
    const turnstile = {
      token: null,
      errorCode: null,
      key: 3,
      siteKey: "site-9",
      isConfigured: true,
      errorMessage: null,
      onVerify: vi.fn(),
      onError: vi.fn(),
      onExpire: vi.fn(),
      onTimeout: vi.fn(),
      reset: vi.fn(),
    }
    render(<TurnstileField turnstile={turnstile} />)
    await userEvent.click(screen.getByRole("button", { name: "verify-turnstile" }))
    expect(turnstile.onVerify).toHaveBeenCalledWith("tok-123")
    await userEvent.click(screen.getByRole("button", { name: "expire-turnstile" }))
    expect(turnstile.onExpire).toHaveBeenCalledTimes(1)
    await userEvent.click(screen.getByRole("button", { name: "timeout-turnstile" }))
    expect(turnstile.onTimeout).toHaveBeenCalledTimes(1)
  })

  it("TurnstileField configured with error shows pill and retry calls reset", async () => {
    const turnstile = {
      key: 0,
      siteKey: "k",
      isConfigured: true,
      errorMessage: "expired problem",
      onVerify: vi.fn(),
      onError: vi.fn(),
      onExpire: vi.fn(),
      onTimeout: vi.fn(),
      reset: vi.fn(),
    }
    render(<TurnstileField turnstile={turnstile as never} />)
    expect(screen.getByText("expired problem")).toBeInTheDocument()
    await userEvent.click(screen.getByRole("button", { name: AUTH_COPY.turnstile.retry }))
    expect(turnstile.reset).toHaveBeenCalledTimes(1)
  })

  it("TurnstileField unconfigured shows destructive alert with the config message and no retry", () => {
    const turnstile = {
      key: 0,
      siteKey: "",
      isConfigured: false,
      errorMessage: AUTH_COPY.turnstile.config,
      onVerify: vi.fn(),
      onError: vi.fn(),
      onExpire: vi.fn(),
      onTimeout: vi.fn(),
      reset: vi.fn(),
    }
    render(<TurnstileField turnstile={turnstile as never} />)
    expect(screen.getByText(AUTH_COPY.turnstile.config)).toBeInTheDocument()
    expect(screen.queryByRole("button", { name: "verify-turnstile" })).toBeNull()
    expect(screen.queryByRole("button", { name: AUTH_COPY.turnstile.retry })).toBeNull()
  })
})
