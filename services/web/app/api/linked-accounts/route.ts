import { NextResponse } from "next/server"
import type { NextRequest } from "next/server"

import { listLinkedAccounts } from "@/lib/users/client"
import { withAuth } from "@/lib/users/session"

export async function GET(request: NextRequest) {
  return withAuth(request, async (sessionId) => {
    const accounts = await listLinkedAccounts(sessionId)
    return NextResponse.json({ accounts })
  })
}
