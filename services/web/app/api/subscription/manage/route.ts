import { NextResponse } from "next/server"
import type { NextRequest } from "next/server"

import { SubscriptionManagementSchema } from "@/features/settings/schemas/subscription-management"
import {
  cancelSubscription,
  pauseSubscription,
  removeScheduledChange,
  resumeSubscription,
} from "@/lib/users/client"
import { withAuth } from "@/lib/users/session"

export async function POST(request: NextRequest) {
  const parsed = SubscriptionManagementSchema.safeParse(await request.json().catch(() => null))
  if (!parsed.success) {
    return NextResponse.json({ error: "invalid_argument" }, { status: 400 })
  }

  return withAuth(
    request,
    async (sessionId) => {
      const input = parsed.data
      let subscription

      switch (input.action) {
        case "cancel":
          subscription = await cancelSubscription(sessionId, input)
          break
        case "pause":
          subscription = await pauseSubscription(sessionId, input)
          break
        case "resume":
          if (input.immediately) {
            subscription = await resumeSubscription(sessionId, { immediately: true })
          } else if (input.at) {
            subscription = await resumeSubscription(sessionId, { at: input.at })
          } else {
            return NextResponse.json({ error: "invalid_argument" }, { status: 400 })
          }
          break
        case "removeScheduledChange":
          subscription = await removeScheduledChange(sessionId)
          break
      }

      return NextResponse.json({ subscription })
    },
    {
      onUsersError: (error) =>
        error.code === "invalid_argument"
          ? NextResponse.json({ error: "invalid_argument" }, { status: 400 })
          : error.code === "failed_precondition"
            ? NextResponse.json({ error: "failed_precondition" }, { status: 409 })
            : null,
    },
  )
}
