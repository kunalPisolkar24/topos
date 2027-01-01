import { act, renderHook } from "@testing-library/react"
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"

import { useIsMobile } from "@/hooks/use-mobile"

function stubViewport(width: number) {
  let listener: (() => void) | null = null
  const mediaQuery = {
    matches: width < 768,
    media: "(max-width: 767px)",
    onchange: null,
    addEventListener: vi.fn((_event: string, cb: () => void) => {
      listener = cb
    }),
    removeEventListener: vi.fn((_event: string, cb: () => void) => {
      if (listener === cb) listener = null
    }),
    addListener: vi.fn(),
    removeListener: vi.fn(),
    dispatchEvent: vi.fn(() => false),
  }
  vi.stubGlobal("matchMedia", vi.fn(() => mediaQuery))
  Object.defineProperty(window, "innerWidth", { value: width, configurable: true })
  return {
    mediaQuery,
    fireChange(nextWidth: number) {
      Object.defineProperty(window, "innerWidth", { value: nextWidth, configurable: true })
      act(() => listener?.())
    },
    hasListener: () => listener !== null,
  }
}

describe("useIsMobile", () => {
  beforeEach(() => {
    vi.unstubAllGlobals()
  })

  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it("reports mobile at mount and reacts to viewport changes", () => {
    const viewport = stubViewport(500)
    const { result } = renderHook(() => useIsMobile())
    expect(window.matchMedia).toHaveBeenCalledWith("(max-width: 767px)")
    expect(result.current).toBe(true)

    viewport.fireChange(1024)
    expect(result.current).toBe(false)

    viewport.fireChange(767)
    expect(result.current).toBe(true)

    viewport.fireChange(768)
    expect(result.current).toBe(false)
  })

  it("reports desktop at mount and removes its listener on unmount", () => {
    const viewport = stubViewport(1280)
    const { result, unmount } = renderHook(() => useIsMobile())
    expect(result.current).toBe(false)
    expect(viewport.hasListener()).toBe(true)

    unmount()
    expect(viewport.mediaQuery.removeEventListener).toHaveBeenCalledWith("change", expect.any(Function))
    expect(viewport.hasListener()).toBe(false)
  })
})
