import { NextResponse } from "next/server"
import type { NextRequest } from "next/server"

import { env } from "@/lib/config/env"
import { CALL_ERROR, CALL_SUCCESS } from "@/lib/observability/constants"
import { getLogger } from "@/lib/observability/logger"
import { getTelemetry } from "@/lib/observability/observability"
import { withAuth } from "@/lib/users/session"

const log = getLogger({ module: "document-parser" })

const UNAVAILABLE_MESSAGE =
  "Document parsing is temporarily unavailable. Please try again later."

function readStringField(payload: unknown, field: string): string | undefined {
  if (payload === null || typeof payload !== "object" || !(field in payload)) {
    return undefined
  }
  const value = payload[field as keyof typeof payload]
  return typeof value === "string" ? value : undefined
}

export async function POST(request: NextRequest) {
  return withAuth(request, async () => {
    const formData = await request.formData()
    const file = formData.get("file")

    if (!(file instanceof File)) {
      return NextResponse.json(
        { error: "A document file is required." },
        { status: 400 },
      )
    }

    const upstream = new FormData()
    upstream.append("file", file)

    const telemetry = getTelemetry()
    const span = telemetry.startDownstreamSpan("document-parser extract", {
      target: "document-parser",
      procedure: "/api/v1/extract",
    })
    const startedAt = performance.now()

    let response: Response
    try {
      response = await fetch(`${env.documentParser.url}/api/v1/extract`, {
        method: "POST",
        headers: { "x-api-key": env.documentParser.apiKey },
        body: upstream,
      })
    } catch (error) {
      telemetry.recordDownstreamCall(
        "document-parser",
        "/api/v1/extract",
        CALL_ERROR,
        performance.now() - startedAt,
      )
      span.end(CALL_ERROR)
      log.error({ err: error }, "document parser fetch failed")
      return NextResponse.json({ error: UNAVAILABLE_MESSAGE }, { status: 502 })
    }

    const callStatus = response.ok ? CALL_SUCCESS : CALL_ERROR
    telemetry.recordDownstreamCall(
      "document-parser",
      "/api/v1/extract",
      callStatus,
      performance.now() - startedAt,
    )
    span.end(callStatus)

    const payload: unknown = await response.json().catch(() => null)

    if (!response.ok) {
      log.warn({ status: response.status }, "document parser rejected upload")
      return NextResponse.json(
        { error: readStringField(payload, "detail") ?? UNAVAILABLE_MESSAGE },
        { status: response.status },
      )
    }

    return NextResponse.json({
      text: readStringField(payload, "text") ?? "",
      truncated:
        payload !== null &&
        typeof payload === "object" &&
        "truncated" in payload &&
        payload.truncated === true,
    })
  })
}
