import type { z } from "zod"

import { ProfileFormSchema } from "@/features/settings/schemas/profile-form"

export type ProfileFormValues = z.infer<typeof ProfileFormSchema>
