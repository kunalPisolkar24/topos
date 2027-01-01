import { useQuery, useQueryClient } from "@tanstack/react-query"
import { render, screen } from "@testing-library/react"
import { describe, expect, it, vi } from "vitest"
import { framerMockState } from "framer-motion"

const h = vi.hoisted(() => ({
  themeProps: null as Record<string, unknown> | null,
  sessionProps: null as Record<string, unknown> | null,
}))

vi.mock("next-themes", async () => {
  const React = await import("react")
  return {
    ThemeProvider: (props: Record<string, unknown>) => {
      h.themeProps = props
      return React.createElement(React.Fragment, null, props.children as React.ReactNode)
    },
    useTheme: () => ({}),
  }
})

vi.mock("next-auth/react", async () => {
  const React = await import("react")
  return {
    SessionProvider: (props: Record<string, unknown>) => {
      h.sessionProps = props
      return React.createElement(React.Fragment, null, props.children as React.ReactNode)
    },
    useSession: () => ({ data: null, status: "unauthenticated" }),
    signIn: vi.fn(),
    signOut: vi.fn(),
  }
})

vi.mock("framer-motion")

import { MotionProvider } from "@/providers/motion-provider"
import { QueryProvider } from "@/providers/query-provider"
import { SessionProvider } from "@/providers/session-provider"
import { ThemeProvider } from "@/providers/theme-provider"

function QueryProbe() {
  const client = useQueryClient()
  const query = useQuery({
    queryKey: ["probe"],
    queryFn: async () => "probe-data",
  })
  return (
    <div>
      <span data-testid="stale">{String(client.getDefaultOptions().queries?.staleTime)}</span>
      <span data-testid="focus">{String(client.getDefaultOptions().queries?.refetchOnWindowFocus)}</span>
      <span>{query.data ?? "loading"}</span>
    </div>
  )
}

describe("providers", () => {
  it("QueryProvider renders children and provides a working client with configured defaults", async () => {
    render(
      <QueryProvider>
        <QueryProbe />
      </QueryProvider>,
    )
    expect(await screen.findByText("probe-data")).toBeInTheDocument()
    expect(screen.getByTestId("stale")).toHaveTextContent("60000")
    expect(screen.getByTestId("focus")).toHaveTextContent("false")
  })

  it("ThemeProvider passes attribute/defaults through to next-themes", () => {
    render(
      <ThemeProvider>
        <p>theme-child</p>
      </ThemeProvider>,
    )
    expect(screen.getByText("theme-child")).toBeInTheDocument()
    expect(h.themeProps).toMatchObject({
      attribute: "class",
      defaultTheme: "dark",
      enableSystem: true,
      disableTransitionOnChange: true,
    })
  })

  it("SessionProvider renders children through next-auth SessionProvider", () => {
    render(
      <SessionProvider>
        <p>session-child</p>
      </SessionProvider>,
    )
    expect(screen.getByText("session-child")).toBeInTheDocument()
    expect(h.sessionProps?.children).toBeDefined()
  })

  it("MotionProvider renders children and features loader resolves the motion-features module", async () => {
    render(
      <MotionProvider>
        <p>motion-child</p>
      </MotionProvider>,
    )
    expect(screen.getByText("motion-child")).toBeInTheDocument()
    const features = framerMockState.lazyProps?.features as () => Promise<unknown>
    expect(typeof features).toBe("function")
    await expect(features()).resolves.toBeDefined()
  })
})
