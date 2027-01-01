import type { z } from "zod"

import { PaymentAddressFormSchema } from "@/features/settings/schemas/payment-address-form"
import { ProfileFormSchema } from "@/features/settings/schemas/profile-form"
import { SubscriptionManagementSchema } from "@/features/settings/schemas/subscription-management"

export type ProfileFormValues = z.infer<typeof ProfileFormSchema>

export type PaymentAddressFormValues = z.infer<typeof PaymentAddressFormSchema>

export type SubscriptionManagementInput = z.infer<typeof SubscriptionManagementSchema>
