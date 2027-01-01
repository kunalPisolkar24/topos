"use client"

import { CircleFadingPlus } from "lucide-react"

import { Button } from "@/components/ui/button"
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip"

import type { SidebarActionsProps } from "./interfaces"

export function SidebarActions({
  collapsed = false,
  onNewChat,
}: SidebarActionsProps) {
  const button = (
    <Button
      type="button"
      variant="outline"
      size={collapsed ? "icon" : "default"}
      onClick={onNewChat}
      aria-label={collapsed ? "New Chat" : undefined}
      className={collapsed ? undefined : "w-full justify-start"}
    >
      <CircleFadingPlus />
      {!collapsed && <span className="truncate">New Chat</span>}
    </Button>
  )

  if (!collapsed) return button

  return (
    <Tooltip>
      <TooltipTrigger asChild>{button}</TooltipTrigger>
      <TooltipContent side="right">New Chat</TooltipContent>
    </Tooltip>
  )
}
