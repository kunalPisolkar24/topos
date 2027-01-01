import { beforeEach, describe, expect, it } from "vitest"

import { useSidebarStore } from "@/features/chat/stores/sidebar-store"

describe("useSidebarStore", () => {
  beforeEach(() => {
    useSidebarStore.setState({ isOpen: true })
  })

  it("starts open", () => {
    expect(useSidebarStore.getState().isOpen).toBe(true)
  })

  it("toggles open state back and forth", () => {
    useSidebarStore.getState().toggle()
    expect(useSidebarStore.getState().isOpen).toBe(false)
    useSidebarStore.getState().toggle()
    expect(useSidebarStore.getState().isOpen).toBe(true)
  })
})
