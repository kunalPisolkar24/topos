import { NextResponse } from "next/server"
import type { NextRequest } from "next/server"

import { getSubscription } from "@/lib/users/client"
import { withAuth } from "@/lib/users/session"

export async function GET(request: NextRequest) {
  return withAuth(request, async (sessionId) => {
    const subscription = await getSubscription(sessionId)
    return NextResponse.json({ subscription })
  })
}
