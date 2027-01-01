import { create } from "zustand"
import { persist } from "zustand/middleware"

import type { SidebarState } from "./interfaces"

export const useSidebarStore = create<SidebarState>()(
  persist(
    (set) => ({
      isOpen: true,
      toggle: () => set((state) => ({ isOpen: !state.isOpen })),
    }),
    {
      name: "sidebar-state",
      partialize: (state) => ({ isOpen: state.isOpen }),
      skipHydration: true,
    },
  ),
)
