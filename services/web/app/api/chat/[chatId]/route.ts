import { NextResponse } from "next/server"
import type { NextRequest } from "next/server"

import { toChatMessage } from "@/features/chat/utils/mappers/to-chat-message"
import { toValidChatTitle } from "@/features/chat/utils/chat/chat-title"
import { deleteChat, getChatHistory, renameChat } from "@/lib/users/client"
import { UsersServiceError } from "@/lib/users/errors"
import { withAuth } from "@/lib/users/session"

type ChatRouteContext = { params: Promise<{ chatId: string }> }

function toChatActionError(error: UsersServiceError) {
  if (error.code === "invalid_argument") {
    return NextResponse.json({ error: "invalid_argument" }, { status: 400 })
  }
  if (error.code === "not_found") {
    return NextResponse.json({ error: "not_found" }, { status: 404 })
  }
  return null
}

export async function GET(
  request: NextRequest,
  { params }: ChatRouteContext,
) {
  const { chatId } = await params
  return withAuth(
    request,
    async (sessionId) => {
      const cursor = request.nextUrl.searchParams.get("cursor") ?? undefined
      const limitParam = Number(request.nextUrl.searchParams.get("limit"))
      const limit =
        Number.isInteger(limitParam) && limitParam > 0 ? Math.min(limitParam, 200) : 50

      const response = await getChatHistory(sessionId, chatId, { cursor, limit })
      const messages = (response.messages ?? [])
        .map(toChatMessage)
        .filter((message) => message !== null)
        .reverse()

      return NextResponse.json({ messages, nextCursor: response.nextCursor })
    },
    {
      onUsersError: (error: UsersServiceError) => {
        if (error.code === "not_found") {
          return NextResponse.json({ error: "Chat not found." }, { status: 404 })
        }
        return null
      },
    },
  )
}

export async function PATCH(
  request: NextRequest,
  { params }: ChatRouteContext,
) {
  const body = (await request.json().catch(() => null)) as { title?: unknown } | null
  const title = typeof body?.title === "string" ? toValidChatTitle(body.title) : null

  if (!title) {
    return NextResponse.json({ error: "invalid_argument" }, { status: 400 })
  }

  const { chatId } = await params
  return withAuth(
    request,
    async (sessionId) => {
      const chat = await renameChat(sessionId, chatId, title)
      return NextResponse.json({ chat })
    },
    { onUsersError: toChatActionError },
  )
}

export async function DELETE(
  request: NextRequest,
  { params }: ChatRouteContext,
) {
  const { chatId } = await params
  return withAuth(
    request,
    async (sessionId) => {
      await deleteChat(sessionId, chatId)
      return NextResponse.json({ ok: true })
    },
    { onUsersError: toChatActionError },
  )
}
