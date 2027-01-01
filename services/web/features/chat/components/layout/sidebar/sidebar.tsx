"use client"

import { m } from "framer-motion"

import { useSidebar } from "@/features/chat/hooks/layout/sidebar/use-sidebar"

import { SIDEBAR_COLLAPSED_WIDTH, SIDEBAR_OPEN_WIDTH } from "../constants"
import { ChatActionDialogs } from "../chat-action-dialogs"
import { SidebarActions } from "./sidebar-actions"
import { SidebarCollapseToggle } from "./sidebar-collapse-toggle"
import { SidebarFooter } from "./sidebar-footer"
import { SidebarHeader } from "./sidebar-header"
import { SidebarHistory } from "./sidebar-history"

export function Sidebar() {
  const { isOpen, collapsed, toggle, chatActions, openNewChat } = useSidebar()

  return (
    <>
      <m.aside
        initial={false}
        animate={{ width: isOpen ? SIDEBAR_OPEN_WIDTH : SIDEBAR_COLLAPSED_WIDTH }}
        transition={{ type: "spring", stiffness: 300, damping: 30 }}
        className="relative z-30 hidden h-full min-h-0 shrink-0 flex-col overflow-hidden border-r border-sidebar-border bg-sidebar text-sidebar-foreground md:flex"
      >
        <SidebarHeader collapsed={collapsed} onToggle={toggle} />

        <div className="px-3 py-2">
          <SidebarActions collapsed={collapsed} onNewChat={openNewChat} />
        </div>

        {!isOpen ? (
          <div className="flex justify-center px-3 pb-2">
            <SidebarCollapseToggle collapsed onToggle={toggle} />
          </div>
        ) : null}

        <SidebarHistory
          collapsed={collapsed}
          onRenameRequest={chatActions.openRename}
          onDeleteRequest={chatActions.openDelete}
        />
        <SidebarFooter collapsed={collapsed} />
      </m.aside>

      <ChatActionDialogs actions={chatActions} />
    </>
  )
}
