"use client"

import { useQuery, useQueryClient } from "@tanstack/react-query"
import type { UseQueryResult } from "@tanstack/react-query"

import type { UseMeOptions } from "@/features/settings/hooks/interfaces"
import { meQuery } from "@/features/settings/services/graphql-documents"
import { gqlFetch } from "@/features/settings/services/query-fetcher"
import { toProfileView } from "@/features/settings/utils/profile/to-profile-view"
import type { UserProfile } from "@/features/settings/interfaces"
import type { UsersServiceUserWire } from "@/lib/users/types"
import { toUsersServiceUser } from "@/lib/users/utils/to-user"

export function useMe({ enabled = true }: UseMeOptions = {}): UseQueryResult<UserProfile> {
  const queryClient = useQueryClient()

  return useQuery({
    queryKey: ["me"],
    staleTime: Infinity,
    enabled,
    queryFn: (): Promise<UserProfile> =>
      gqlFetch<UsersServiceUserWire>(meQuery, {}, queryClient).then((wire) =>
        toProfileView(toUsersServiceUser(wire)),
      ),
  })
}
