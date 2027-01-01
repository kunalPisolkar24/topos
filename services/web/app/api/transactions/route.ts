import { NextResponse } from "next/server"
import type { NextRequest } from "next/server"

import { publicEnv } from "@/lib/config/public-env"
import { listTransactions } from "@/lib/users/client"
import { withAuth } from "@/lib/users/session"

const DEFAULT_PAGE_SIZE = 10
const MAX_PAGE_SIZE = 100

function parseNonNegativeInt(value: string | null, fallback: number): number {
  const parsed = Number(value)
  return Number.isInteger(parsed) && parsed >= 0 ? parsed : fallback
}

function parsePageSize(value: string | null): number {
  const parsed = parseNonNegativeInt(value, DEFAULT_PAGE_SIZE)
  return Math.min(Math.max(parsed, 1), MAX_PAGE_SIZE)
}

export async function GET(request: NextRequest) {
  return withAuth(request, async (sessionId) => {
    const params = request.nextUrl.searchParams
    const statuses = params
      .getAll("statuses")
      .flatMap((value) => value.split(","))
      .map((status) => status.trim())
      .filter(Boolean)
    const billedFrom = params.get("billedFrom")
    const billedTo = params.get("billedTo")
    if (
      (billedFrom && Number.isNaN(Date.parse(billedFrom))) ||
      (billedTo && Number.isNaN(Date.parse(billedTo)))
    ) {
      return NextResponse.json({ error: "Bad Request" }, { status: 400 })
    }

    const result = await listTransactions(
      sessionId,
      {
        offset: parseNonNegativeInt(params.get("offset"), 0),
        pageSize: parsePageSize(params.get("pageSize")),
        statuses,
        billedFrom: billedFrom || null,
        billedTo: billedTo || null,
        invoiceContains: params.get("invoiceContains") ?? "",
      },
      publicEnv.paddle.environment,
    )
    return NextResponse.json(result)
  })
}
