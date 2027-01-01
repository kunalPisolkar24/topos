import { z } from "zod"

import { isPaddleSupportedCountryCode } from "@/features/settings/utils/billing/paddle-countries"

export const PaymentAddressFormSchema = z.object({
  firstLine: z.string().trim().max(1024, "Address line 1 is too long"),
  secondLine: z.string().trim().max(1024, "Address line 2 is too long"),
  city: z.string().trim().max(200, "City is too long"),
  region: z.string().trim().max(200, "Region is too long"),
  postalCode: z.string().trim().max(200, "Postal code is too long"),
  countryCode: z
    .string()
    .trim()
    .transform((value) => value.toUpperCase())
    .refine(
      (value) => /^[A-Z]{2}$/.test(value) && isPaddleSupportedCountryCode(value),
      "Select a country",
    ),
})
