// @vitest-environment node
import type { ReactElement } from "react"
import { describe, expect, it, vi } from "vitest"

const markers = vi.hoisted(() => {
  const make = (name: string) => {
    const Marker = () => null
    Marker.displayName = name
    return Marker
  }
  return {
    LoginForm: make("LoginForm"),
    SignupForm: make("SignupForm"),
    ChatView: make("ChatView"),
    Sidebar: make("Sidebar"),
    MobileSidebar: make("MobileSidebar"),
    SettingsView: make("SettingsView"),
    UpgradeView: make("UpgradeView"),
    About: make("About"),
    Contact: make("Contact"),
    Privacy: make("Privacy"),
    Support: make("Support"),
    Terms: make("Terms"),
    HeroSection: make("HeroSection"),
    Testimonials: make("Testimonials"),
    Pricing: make("Pricing"),
    Faq: make("Faq"),
    Navigation: make("Navigation"),
    Footer: make("Footer"),
    ThemeToggle: make("ThemeToggle"),
  }
})

vi.mock("@/features/auth/components/login", () => ({ LoginForm: markers.LoginForm }))
vi.mock("@/features/auth/components/signup", () => ({ SignupForm: markers.SignupForm }))
vi.mock("@/features/chat/components/chat-view", () => ({ ChatView: markers.ChatView }))
vi.mock("@/features/chat/components/layout", () => ({
  Sidebar: markers.Sidebar,
  MobileSidebar: markers.MobileSidebar,
}))
vi.mock("@/features/settings/components/layout/settings-view", () => ({
  SettingsView: markers.SettingsView,
}))
vi.mock("@/features/upgrade/components/upgrade-view", () => ({ UpgradeView: markers.UpgradeView }))
vi.mock("@/features/landing/components/about", () => ({ About: markers.About }))
vi.mock("@/features/landing/components/contact", () => ({ Contact: markers.Contact }))
vi.mock("@/features/landing/components/privacy", () => ({ Privacy: markers.Privacy }))
vi.mock("@/features/landing/components/support", () => ({ Support: markers.Support }))
vi.mock("@/features/landing/components/terms", () => ({ Terms: markers.Terms }))
vi.mock("@/features/landing/components/hero", () => ({ HeroSection: markers.HeroSection }))
vi.mock("@/features/landing/components/testimonials", () => ({
  Testimonials: markers.Testimonials,
}))
vi.mock("@/features/landing/components/pricing", () => ({ Pricing: markers.Pricing }))
vi.mock("@/features/landing/components/faq", () => ({ Faq: markers.Faq }))
vi.mock("@/features/landing/components/navigation", () => ({ Navigation: markers.Navigation }))
vi.mock("@/features/landing/components/footer", () => ({ Footer: markers.Footer }))
vi.mock("@/components/ui/theme-toggle", () => ({ ThemeToggle: markers.ThemeToggle }))
vi.mock("@/lib/fonts", () => ({
  inter: { variable: "font-inter" },
  teko: { variable: "font-teko" },
  merriweather: { variable: "font-merriweather" },
}))

import RootLayout, { metadata as rootMetadata } from "@/app/layout"
import AuthLayout from "@/app/(auth)/layout"
import LoginPage, { metadata as loginMetadata, instant as loginInstant } from "@/app/(auth)/login/page"
import SignupPage, { metadata as signupMetadata } from "@/app/(auth)/signup/page"
import AboutPage, { metadata as aboutMetadata } from "@/app/(landing)/about/page"
import ContactPage, { metadata as contactMetadata } from "@/app/(landing)/contact/page"
import LandingLayout from "@/app/(landing)/layout"
import Home from "@/app/(landing)/page"
import PrivacyPage, { metadata as privacyMetadata } from "@/app/(landing)/privacy/page"
import SupportPage, { metadata as supportMetadata } from "@/app/(landing)/support/page"
import TermsPage, { metadata as termsMetadata } from "@/app/(landing)/terms/page"
import ChatPage, { metadata as chatMetadata } from "@/app/(main)/chat/page"
import ChatSessionRoute, { metadata as chatSessionMetadata } from "@/app/(main)/chat/[chatId]/page"
import MainLayout from "@/app/(main)/layout"
import SettingsPage, { metadata as settingsMetadata } from "@/app/(main)/settings/page"
import UpgradePage, { metadata as upgradeMetadata } from "@/app/(main)/upgrade/page"
import { authErrorMessage } from "@/features/auth/errors"
import { MotionProvider } from "@/providers/motion-provider"
import { QueryProvider } from "@/providers/query-provider"
import { SessionProvider } from "@/providers/session-provider"
import { ThemeProvider } from "@/providers/theme-provider"
import { Toaster } from "@/components/ui/toast"
import { TooltipProvider } from "@/components/ui/tooltip"

type El = ReactElement<Record<string, unknown>>

function childrenOf(el: El): El[] {
  const c = el.props.children
  if (c === null || c === undefined) return []
  return (Array.isArray(c) ? c : [c]) as El[]
}

function findAll(el: El, pred: (e: El) => boolean): El[] {
  const found: El[] = []
  const walk = (node: unknown) => {
    if (!node || typeof node !== "object" || !("props" in (node as object))) return
    const e = node as El
    if (pred(e)) found.push(e)
    const kids = e.props.children
    if (Array.isArray(kids)) kids.forEach(walk)
    else if (kids) walk(kids)
  }
  walk(el)
  return found
}

describe("static landing pages mount their feature sections with metadata", () => {
  it("about/contact/privacy/support/terms pages", async () => {
    const cases = [
      [AboutPage, markers.About, aboutMetadata, "About | Detect AI"],
      [ContactPage, markers.Contact, contactMetadata, "Contact | Detect AI"],
      [PrivacyPage, markers.Privacy, privacyMetadata, "Privacy Policy | Detect AI"],
      [SupportPage, markers.Support, supportMetadata, "Support | Detect AI"],
      [TermsPage, markers.Terms, termsMetadata, "Terms of Service | Detect AI"],
    ] as const
    for (const [page, markerComponent, metadata, title] of cases) {
      const el = page() as El
      expect(el.type).toBe(markerComponent)
      expect(metadata.title).toBe(title)
      expect(typeof metadata.description).toBe("string")
    }
  })

  it("landing home composes hero, testimonials, pricing, faq in order", () => {
    const el = Home() as El
    const types = childrenOf(el).map((c) => c.type)
    expect(types).toEqual([markers.HeroSection, markers.Testimonials, markers.Pricing, markers.Faq])
  })

  it("landing layout wraps children between navigation and footer", () => {
    const el = LandingLayout({ children: "page-body" }) as unknown as El
    const kids = childrenOf(el)
    expect(kids[0].type).toBe(markers.Navigation)
    expect(kids[1].type).toBe("main")
    expect(kids[1].props.children).toBe("page-body")
    expect(kids[2].type).toBe(markers.Footer)
  })
})

describe("auth pages", () => {
  it("signup page mounts SignupForm with metadata", () => {
    const el = SignupPage() as El
    expect(el.type).toBe(markers.SignupForm)
    expect(signupMetadata.title).toBe("Sign up | Detect AI")
  })

  it("login with no params: no callback, no initial error; instant=false and metadata", async () => {
    expect(loginInstant).toBe(false)
    expect(loginMetadata.title).toBe("Log in | Detect AI")
    const el = (await LoginPage({ searchParams: Promise.resolve({}) })) as El
    expect(el.type).toBe(markers.LoginForm)
    expect(el.props.callbackUrl).toBeUndefined()
    expect(el.props.initialError).toBeNull()
  })

  it("login code param maps through authErrorMessage and callbackUrl passes through", async () => {
    const el = (await LoginPage({
      searchParams: Promise.resolve({ code: "invalid_credentials", callbackUrl: "/settings" }),
    })) as El
    expect(el.props.callbackUrl).toBe("/settings")
    expect(el.props.initialError).toBe(authErrorMessage("invalid_credentials"))
  })

  it("login OAuthCallbackError maps to service_unavailable; other errors pass through as codes", async () => {
    const oauth = (await LoginPage({
      searchParams: Promise.resolve({ error: "OAuthCallbackError" }),
    })) as El
    expect(oauth.props.initialError).toBe(authErrorMessage("service_unavailable"))
    const other = (await LoginPage({
      searchParams: Promise.resolve({ error: "email_taken" }),
    })) as El
    expect(other.props.initialError).toBe(authErrorMessage("email_taken"))
  })

  it("login array params take the first value", async () => {
    const el = (await LoginPage({
      searchParams: Promise.resolve({ code: ["email_mismatch", "ignored"], callbackUrl: ["/a", "/b"] }),
    })) as El
    expect(el.props.callbackUrl).toBe("/a")
    expect(el.props.initialError).toBe(authErrorMessage("email_mismatch"))
  })

  it("code takes precedence over error param", async () => {
    const el = (await LoginPage({
      searchParams: Promise.resolve({ code: "verification_failed", error: "OAuthCallbackError" }),
    })) as El
    expect(el.props.initialError).toBe(authErrorMessage("verification_failed"))
  })

  it("auth layout contains theme toggle, brand logo, and children", () => {
    const el = AuthLayout({ children: "auth-body" }) as unknown as El
    expect(el.type).toBe("main")
    expect(findAll(el, (e) => e.type === markers.ThemeToggle)).toHaveLength(1)
    const inner = childrenOf(el)[2]
    expect(childrenOf(inner).at(-1)).toBe("auth-body")
  })
})

describe("main app pages", () => {
  it("chat page mounts ChatView keyed new with chat metadata", () => {
    const el = ChatPage() as El
    expect(el.type).toBe(markers.ChatView)
    expect(el.key).toBe("new")
    expect(chatMetadata.title).toBe("Chat | Detect AI")
  })

  it("chat session route wraps async page in Suspense; inner page passes chatId and key", async () => {
    const params = Promise.resolve({ chatId: "chat-9" })
    const el = ChatSessionRoute({ params }) as unknown as El
    expect(el.props.fallback).toBeNull()
    const inner = el.props.children as El
    expect(inner.props.params).toBe(params)
    const rendered = (await (inner.type as (p: never) => Promise<El>)(inner.props as never)) as El
    expect(rendered.type).toBe(markers.ChatView)
    expect(rendered.props.chatId).toBe("chat-9")
    expect(rendered.key).toBe("chat-9")
    expect(chatSessionMetadata).toEqual(chatMetadata)
  })

  it("settings page wraps SettingsView in main + Suspense", () => {
    const el = SettingsPage() as El
    expect(el.type).toBe("main")
    const views = findAll(el, (e) => e.type === markers.SettingsView)
    expect(views).toHaveLength(1)
    expect(settingsMetadata.title).toBe("Settings | Detect AI")
  })

  it("upgrade page mounts UpgradeView inside scrollable main", () => {
    const el = UpgradePage() as El
    expect(el.type).toBe("main")
    expect(findAll(el, (e) => e.type === markers.UpgradeView)).toHaveLength(1)
    expect(upgradeMetadata.title).toBe("Upgrade | Detect AI")
  })

  it("main layout places sidebar, mobile sidebar, and children in the shell", () => {
    const el = MainLayout({ children: "main-body" } as never) as unknown as El
    expect(findAll(el, (e) => e.type === markers.Sidebar)).toHaveLength(1)
    expect(findAll(el, (e) => e.type === markers.MobileSidebar)).toHaveLength(1)
    const contentColumn = childrenOf(el)[1]
    expect(childrenOf(contentColumn).at(-1)).toBe("main-body")
  })
})

describe("root layout", () => {
  it("nests providers in order inside html/body with toaster and metadata", () => {
    expect(rootMetadata.title).toBe("DetectAI")
    const el = RootLayout({ children: "root-body" } as never) as unknown as El
    expect(el.type).toBe("html")
    expect(el.props.className).toContain("font-inter")
    expect(el.props.className).toContain("font-teko")
    expect(el.props.className).toContain("font-merriweather")
    const body = childrenOf(el)[0]
    expect(body.type).toBe("body")
    const chain: unknown[] = []
    let node: El = childrenOf(body)[0]
    while (node) {
      chain.push(node.type)
      const kids = childrenOf(node)
      if (node.type === TooltipProvider) {
        expect(kids[0]).toBe("root-body")
        expect((kids[1] as El).type).toBe(Toaster)
        break
      }
      node = kids[0]
    }
    expect(chain).toEqual([ThemeProvider, MotionProvider, QueryProvider, SessionProvider, TooltipProvider])
  })
})
