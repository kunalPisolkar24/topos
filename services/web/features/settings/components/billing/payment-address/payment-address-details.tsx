import { MapPin } from "lucide-react"

import type { PaymentAddressDetailsProps } from "@/features/settings/components/billing/payment-address/interfaces"

export function PaymentAddressDetails({ lines }: PaymentAddressDetailsProps) {
  return (
    <div className="flex flex-wrap items-start gap-4">
      <span className="flex size-10 shrink-0 items-center justify-center rounded-lg bg-blue-500/10 text-blue-600 dark:text-blue-400">
        <MapPin className="size-5" aria-hidden="true" />
      </span>
      <div className="min-w-0 flex-1 basis-48 space-y-1 break-words">
        {lines.map((line, index) => (
          <p
            key={line}
            className={
              index === 0 ? "text-sm font-medium" : "text-sm text-muted-foreground"
            }
          >
            {line}
          </p>
        ))}
      </div>
    </div>
  )
}
