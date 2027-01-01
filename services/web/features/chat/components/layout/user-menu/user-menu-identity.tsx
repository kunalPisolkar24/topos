import type { UserMenuIdentityProps } from "./interfaces"

export function UserMenuIdentity({ userName, userEmail }: UserMenuIdentityProps) {
  return (
    <span className="flex flex-col gap-1 py-1">
      <span className="flex items-center gap-2">
        <span className="truncate text-sm font-medium">{userName}</span>
      </span>
      <span className="truncate text-xs text-muted-foreground">{userEmail}</span>
    </span>
  )
}
