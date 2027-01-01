import { NextResponse } from "next/server"
import type { NextRequest } from "next/server"

import { publicEnv } from "@/lib/config/public-env"
import { getLogger } from "@/lib/observability/logger"
import { getTransactionInvoiceURL } from "@/lib/users/client"

const log = getLogger({ module: "payments" })
import { UsersServiceError } from "@/lib/users/errors"
import { withAuth } from "@/lib/users/session"

export async function GET(
  request: NextRequest,
  { params }: { params: Promise<{ transactionId: string }> },
) {
  const { transactionId } = await params
  return withAuth(
    request,
    async (sessionId) => {
      const invoice = await getTransactionInvoiceURL(
        sessionId,
        transactionId,
        publicEnv.paddle.environment,
      )
      if (!invoice.url) {
        log.warn({ field: "url" }, "empty downstream response")
        return NextResponse.json({ error: "Bad Gateway" }, { status: 502 })
      }
      return NextResponse.json(invoice)
    },
    {
      onUsersError: (error: UsersServiceError) => {
        if (error.code === "failed_precondition") {
          return NextResponse.json({ error: "Invoice unavailable" }, { status: 409 })
        }
        if (error.code === "not_found") {
          return NextResponse.json({ error: "Transaction not found" }, { status: 404 })
        }
        return null
      },
    },
  )
}
