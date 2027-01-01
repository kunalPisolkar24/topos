import { z } from "zod"

const futureDate = z
  .string()
  .refine((value) => {
    const time = Date.parse(value)
    return !Number.isNaN(time) && time > Date.now()
  }, "Select a future date")

const effectiveFrom = z.enum(["immediately", "next_billing_period"])

export const SubscriptionManagementSchema = z.union([
  z.object({
    action: z.literal("cancel"),
    effectiveFrom,
  }),
  z.object({
    action: z.literal("pause"),
    effectiveFrom,
    resumeAt: futureDate.optional(),
  }),
  z
    .object({
      action: z.literal("resume"),
      immediately: z.boolean(),
      at: futureDate.optional(),
    })
    .superRefine((value, ctx) => {
      if (value.immediately && value.at) {
        ctx.addIssue({
          code: "custom",
          message: "Choose either immediate or a date",
          path: ["at"],
        })
      }
      if (!value.immediately && !value.at) {
        ctx.addIssue({
          code: "custom",
          message: "Select a resume date",
          path: ["at"],
        })
      }
    }),
  z.object({
    action: z.literal("removeScheduledChange"),
  }),
])
