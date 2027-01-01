import { NextResponse } from "next/server"
import type { NextRequest } from "next/server"

import { listChats } from "@/lib/users/client"
import { withAuth } from "@/lib/users/session"

export async function GET(request: NextRequest) {
  return withAuth(request, async (sessionId) => {
    const cursor = request.nextUrl.searchParams.get("cursor") ?? ""
    const limitParam = request.nextUrl.searchParams.get("limit")
    const parsedLimit = limitParam ? Number(limitParam) : undefined
    const limit =
      parsedLimit !== undefined && Number.isInteger(parsedLimit) ? parsedLimit : undefined

    const { chats, nextCursor } = await listChats(sessionId, { cursor, limit })
    return NextResponse.json({ chats, nextCursor })
  })
}
