import { render } from "@testing-library/react"
import { beforeEach, describe, expect, it, vi } from "vitest"

const h = vi.hoisted(() => ({
  resolvedTheme: undefined as string | undefined,
  widgetProps: null as Record<string, unknown> | null,
}))

vi.mock("@marsidev/react-turnstile", async () => {
  const React = await import("react")
  return {
    Turnstile: (props: Record<string, unknown>) => {
      h.widgetProps = props
      return React.createElement("div", { "data-testid": "turnstile-widget" })
    },
  }
})

vi.mock("next-themes", () => ({
  useTheme: () => ({ resolvedTheme: h.resolvedTheme }),
}))

import { TurnstileWidget } from "@/components/ui/turnstile"

beforeEach(() => {
  h.widgetProps = null
})

describe("TurnstileWidget", () => {
  it("passes siteKey and callbacks through with dark options", () => {
    h.resolvedTheme = "dark"
    const onVerify = vi.fn()
    const onError = vi.fn()
    const onExpire = vi.fn()
    const onTimeout = vi.fn()
    render(
      <TurnstileWidget
        siteKey="site-key-1"
        onVerify={onVerify}
        onError={onError}
        onExpire={onExpire}
        onTimeout={onTimeout}
      />,
    )
    expect(h.widgetProps).toMatchObject({
      siteKey: "site-key-1",
      onSuccess: onVerify,
      onError,
      onExpire,
      onTimeout,
      options: {
        theme: "dark",
        size: "normal",
        retry: "never",
        refreshExpired: "manual",
        refreshTimeout: "manual",
      },
    })
  })

  it("uses light theme when resolvedTheme is not dark", () => {
    h.resolvedTheme = "light"
    render(<TurnstileWidget siteKey="k" onVerify={vi.fn()} />)
    expect((h.widgetProps?.options as Record<string, unknown>).theme).toBe("light")
    expect(h.widgetProps?.onError).toBeUndefined()
    expect(h.widgetProps?.onExpire).toBeUndefined()
    expect(h.widgetProps?.onTimeout).toBeUndefined()
  })

  it("uses light theme when resolvedTheme is undefined", () => {
    h.resolvedTheme = undefined
    render(<TurnstileWidget siteKey="k" onVerify={vi.fn()} />)
    expect((h.widgetProps?.options as Record<string, unknown>).theme).toBe("light")
  })
})
