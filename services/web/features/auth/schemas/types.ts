import type { z } from "zod"

import { LoginSchema, SignupSchema } from "@/features/auth/schemas/auth"

export type SignupValues = z.infer<typeof SignupSchema>
export type LoginValues = z.infer<typeof LoginSchema>
