import type { VariantProps } from "class-variance-authority"

import type { badgeVariants } from "@/components/ui/badge"

export type TransactionStatusBadgeVariant = NonNullable<
  VariantProps<typeof badgeVariants>["variant"]
>
