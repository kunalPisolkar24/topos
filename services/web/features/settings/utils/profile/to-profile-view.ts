import type { UserProfile } from "@/features/settings/interfaces"
import type { UsersServiceUser } from "@/lib/users/types"

export function toProfileView(user: UsersServiceUser): UserProfile {
  const name =
    user.name?.trim() ||
    [user.firstName, user.lastName].filter(Boolean).join(" ").trim() ||
    user.email

  return {
    id: user.id,
    name,
    firstName: user.firstName ?? "",
    lastName: user.lastName ?? "",
    email: user.email,
    image: user.image ?? null,
    createdAt: user.createdAt ?? null,
    emailVerified: user.emailVerified ?? false,
  }
}
