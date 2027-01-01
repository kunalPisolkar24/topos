import { NextResponse } from "next/server"
import type { NextRequest } from "next/server"

import { getUsage } from "@/lib/users/client"
import { withAuth } from "@/lib/users/session"

export async function GET(request: NextRequest) {
  return withAuth(request, async (sessionId) => {
    const usage = await getUsage(sessionId)
    return NextResponse.json({ usage })
  })
}
