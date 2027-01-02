import type { UsersServiceUser, UsersServiceUserWire } from "../types"

export function toUsersServiceUser(wire: UsersServiceUserWire): UsersServiceUser {
  const user: UsersServiceUser = { id: wire.id, email: wire.email }
  if (wire.username) user.username = wire.username
  if (wire.name) user.name = wire.name
  if (wire.firstName) user.firstName = wire.firstName
  if (wire.lastName) user.lastName = wire.lastName
  if (wire.avatarUrl) user.image = wire.avatarUrl
  if (wire.emailVerified !== undefined) user.emailVerified = wire.emailVerified
  if (wire.createdAt) user.createdAt = wire.createdAt
  return user
}
