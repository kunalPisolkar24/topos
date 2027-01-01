"use client"

import { CircleFadingPlus, Menu } from "lucide-react"

import { BrandLogo } from "@/components/ui/brand-logo"
import { Button } from "@/components/ui/button"
import {
  Sheet,
  SheetContent,
  SheetTitle,
  SheetTrigger,
} from "@/components/ui/sheet"
import { useMobileSidebar } from "@/features/chat/hooks/layout/sidebar/use-mobile-sidebar"

import { ChatActionDialogs } from "../chat-action-dialogs"
import { SidebarActions } from "./sidebar-actions"
import { SidebarFooter } from "./sidebar-footer"
import { SidebarHeader } from "./sidebar-header"
import { SidebarHistory } from "./sidebar-history"

export function MobileSidebar() {
  const { open, setOpen, close, chatActions, openNewChat, handleRenameRequest } =
    useMobileSidebar()

  return (
    <header className="sticky top-0 z-40 flex h-14 shrink-0 items-center justify-between border-b border-border bg-background px-4 md:hidden">
      <Sheet open={open} onOpenChange={setOpen}>
        <SheetTrigger asChild>
          <Button
            type="button"
            variant="ghost"
            size="icon"
            aria-label="Open navigation"
            className="-ml-2"
          >
            <Menu />
          </Button>
        </SheetTrigger>
        <SheetContent side="left" sidebar>
          <SheetTitle className="sr-only">Navigation</SheetTitle>
          <SidebarHeader />
          <div className="px-3 py-2">
            <SidebarActions onNewChat={openNewChat} />
          </div>
          <SidebarHistory
            onNavigate={close}
            onRenameRequest={handleRenameRequest}
            onDeleteRequest={chatActions.openDelete}
          />
          <SidebarFooter onNavigate={close} />
        </SheetContent>
      </Sheet>

      <ChatActionDialogs actions={chatActions} />

      <div className="flex flex-1 justify-center px-2">
        <BrandLogo size="sm" />
      </div>

      <Button
        type="button"
        variant="ghost"
        size="icon"
        aria-label="New chat"
        onClick={openNewChat}
        className="-mr-2"
      >
        <CircleFadingPlus />
      </Button>
    </header>
  )
}
