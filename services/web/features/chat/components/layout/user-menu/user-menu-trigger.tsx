import { ChevronsUpDown } from "lucide-react"

import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar"
import { Button } from "@/components/ui/button"

import type { UserMenuTriggerProps } from "./interfaces"

export function UserMenuTrigger({
  collapsed,
  isAuthenticated,
  userName,
  userEmail,
  userImage,
  avatarAltName,
  initials,
  ref,
  ...props
}: UserMenuTriggerProps) {
  return (
    <Button
      type="button"
      variant="ghost"
      size={collapsed ? "icon" : "account"}
      aria-label={isAuthenticated ? "Open account menu" : "Sign in"}
      className={collapsed ? "mx-auto" : "w-full"}
      ref={ref}
      {...props}
    >
      <Avatar>
        <AvatarImage src={userImage} alt={avatarAltName} />
        <AvatarFallback brand>{initials}</AvatarFallback>
      </Avatar>
      {!collapsed ? (
        <>
          <span className="flex min-w-0 flex-1 flex-col items-start text-left">
            <span className="w-full truncate text-sm font-medium">{userName}</span>
            <span className="w-full truncate text-xs text-muted-foreground">{userEmail}</span>
          </span>
          <ChevronsUpDown className="size-4 shrink-0 opacity-50" />
        </>
      ) : null}
    </Button>
  )
}
