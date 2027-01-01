import { NextResponse } from "next/server"
import type { NextRequest } from "next/server"

import { ProfileFormSchema } from "@/features/settings/schemas/profile-form"
import { toProfileView } from "@/features/settings/utils/profile/to-profile-view"
import { getMe, updateProfile } from "@/lib/users/client"
import { withAuth } from "@/lib/users/session"

export async function GET(request: NextRequest) {
  return withAuth(request, async (sessionId) => {
    const user = await getMe(sessionId)
    return NextResponse.json({ user: toProfileView(user) })
  })
}

export async function PATCH(request: NextRequest) {
  const parsed = ProfileFormSchema.safeParse(await request.json().catch(() => null))
  if (!parsed.success) {
    return NextResponse.json({ error: "invalid_argument" }, { status: 400 })
  }

  return withAuth(
    request,
    async (sessionId) => {
      const user = await updateProfile(sessionId, parsed.data)
      return NextResponse.json({ user: toProfileView(user) })
    },
    {
      onUsersError: (error) =>
        error.code === "invalid_argument"
          ? NextResponse.json({ error: "invalid_argument" }, { status: 400 })
          : null,
    },
  )
}
