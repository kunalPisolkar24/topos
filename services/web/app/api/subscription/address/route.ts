import { NextResponse } from "next/server"
import type { NextRequest } from "next/server"

import { PaymentAddressFormSchema } from "@/features/settings/schemas/payment-address-form"
import { updatePaymentAddress } from "@/lib/users/client"
import { withAuth } from "@/lib/users/session"

export async function PATCH(request: NextRequest) {
  const parsed = PaymentAddressFormSchema.safeParse(await request.json().catch(() => null))
  if (!parsed.success) {
    return NextResponse.json({ error: "invalid_argument" }, { status: 400 })
  }

  return withAuth(
    request,
    async (sessionId) => {
      const subscription = await updatePaymentAddress(sessionId, parsed.data)
      return NextResponse.json({ subscription })
    },
    {
      onUsersError: (error) =>
        error.code === "invalid_argument"
          ? NextResponse.json({ error: "invalid_argument" }, { status: 400 })
          : null,
    },
  )
}
