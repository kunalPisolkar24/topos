import { getToken } from "next-auth/jwt"
import { NextResponse } from "next/server"

import { env } from "@/lib/config/env"
import { getLogger } from "@/lib/observability/logger"

const log = getLogger({ module: "graphql-proxy" })

const blockedRootFields = /\b(login|register|oauthSignIn)\s*\(/

function errorResponse(message: string, code: string, status: number): NextResponse {
  return NextResponse.json({ errors: [{ message, extensions: { code } }] }, { status })
}

export async function POST(request: Request): Promise<NextResponse> {
  if (!request.headers.get("content-type")?.includes("application/json")) {
    return errorResponse("expected application/json", "INVALID_ARGUMENT", 415)
  }

  const token = await getToken({ req: request, secret: env.auth.secret })
  const sessionId = typeof token?.sessionId === "string" ? token.sessionId : null
  const userId = typeof token?.sub === "string" ? token.sub : null
  if (!sessionId || !userId) {
    return errorResponse("unauthenticated", "UNAUTHENTICATED", 401)
  }

  const body = (await request.json().catch(() => null)) as {
    query?: unknown
    variables?: unknown
    operationName?: unknown
  } | null
  const query = typeof body?.query === "string" ? body.query : null
  if (!query) {
    return errorResponse("expected a GraphQL query string", "INVALID_ARGUMENT", 400)
  }
  if (blockedRootFields.test(query)) {
    return errorResponse("operation not allowed through this proxy", "FORBIDDEN", 403)
  }

  try {
    const response = await fetch(env.gateway.url, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        "X-Session-Id": sessionId,
        "X-User-Id": userId,
      },
      body: JSON.stringify({
        query,
        variables: body?.variables ?? {},
        operationName: typeof body?.operationName === "string" ? body.operationName : undefined,
      }),
    })
    const text = await response.text()
    return new NextResponse(text, {
      status: response.status,
      headers: {
        "Content-Type": response.headers.get("content-type") ?? "application/json",
      },
    })
  } catch (error) {
    log.error({ err: error }, "gateway request failed")
    return errorResponse("gateway unavailable", "UNAVAILABLE", 502)
  }
}
