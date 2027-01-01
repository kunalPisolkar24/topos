import { NextResponse } from "next/server"
import type { NextRequest } from "next/server"

import { listSessions } from "@/lib/users/client"
import { withAuth } from "@/lib/users/session"

export async function GET(request: NextRequest) {
  return withAuth(request, async (sessionId) => {
    const { sessions } = await listSessions(sessionId)
    return NextResponse.json({ sessions })
  })
}
