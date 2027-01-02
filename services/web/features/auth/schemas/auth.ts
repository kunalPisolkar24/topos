import { z } from "zod"

export const SignupSchema = z
  .object({
    email: z.email({ message: "Please enter a valid email address" }),
    username: z
      .string()
      .transform((value) => value.trim().toLowerCase())
      .pipe(
        z
          .string()
          .regex(/^[a-z0-9_]{3,30}$/, {
            message: "Username must be 3–30 characters: lowercase letters, numbers, or underscores",
          }),
      ),
    firstName: z.string().min(1, { message: "Please enter your first name" }),
    lastName: z.string().min(1, { message: "Please enter your last name" }),
    password: z.string().min(8, { message: "Password must be at least 8 characters long" }),
    confirmPassword: z
      .string()
      .min(8, { message: "Password must be at least 8 characters long" }),
  })
  .refine((data) => data.password === data.confirmPassword, {
    message: "Passwords must match",
    path: ["confirmPassword"],
  })

export const LoginSchema = z.object({
  email: z.email({ message: "Please enter a valid email address" }),
  password: z.string().min(1, { message: "Please enter your password" }),
})
