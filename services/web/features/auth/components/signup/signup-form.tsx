"use client"

import {
  AtSignIcon,
  SquareUnlock02Icon,
  UserIcon,
} from "@hugeicons/core-free-icons"
import { ArrowRight } from "lucide-react"

import { Button } from "@/components/ui/button"
import { Spinner } from "@/components/ui/spinner"
import { ErrorPill } from "@/components/ui/error-pill"
import {
  Form,
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from "@/components/ui/form"
import { Input } from "@/components/ui/input"
import { PasswordInput } from "@/components/ui/password-input"
import { AuthCard } from "@/features/auth/components/auth-card"
import { TurnstileField } from "@/features/auth/components/turnstile-field"
import { AUTH_COPY } from "@/features/auth/constants"
import { useSignupForm } from "@/features/auth/hooks/signup/use-signup-form"

export function SignupForm() {
  const { form, turnstile, handleSubmit, canSubmit, submitHint, isSubmitting, errorMessage } =
    useSignupForm()

  return (
    <AuthCard
      label={AUTH_COPY.signup.label}
      title={AUTH_COPY.signup.title}
      backHref={AUTH_COPY.signup.backHref}
      backLabel={AUTH_COPY.signup.backLabel}
    >
      <Form {...form}>
        <form onSubmit={handleSubmit} className="space-y-4">
          <div className="grid grid-cols-1 items-start gap-4 sm:grid-cols-2">
            <FormField
              control={form.control}
              name="firstName"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>{AUTH_COPY.fields.firstName.label}</FormLabel>
                  <FormControl>
                    <Input
                      {...field}
                      icon={UserIcon}
                      autoComplete="given-name"
                      placeholder={AUTH_COPY.fields.firstName.placeholder}
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
            <FormField
              control={form.control}
              name="lastName"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>{AUTH_COPY.fields.lastName.label}</FormLabel>
                  <FormControl>
                    <Input
                      {...field}
                      icon={UserIcon}
                      autoComplete="family-name"
                      placeholder={AUTH_COPY.fields.lastName.placeholder}
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />
          </div>
          <FormField
            control={form.control}
            name="email"
            render={({ field }) => (
              <FormItem>
                <FormLabel>{AUTH_COPY.fields.email.label}</FormLabel>
                <FormControl>
                  <Input
                    {...field}
                    icon={AtSignIcon}
                    type="email"
                    autoComplete="email"
                    placeholder={AUTH_COPY.fields.email.placeholder}
                  />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
          <FormField
            control={form.control}
            name="username"
            render={({ field, fieldState }) => (
              <FormItem>
                <FormLabel>{AUTH_COPY.fields.username.label}</FormLabel>
                <FormControl>
                  <Input
                    {...field}
                    icon={UserIcon}
                    autoComplete="username"
                    placeholder={AUTH_COPY.fields.username.placeholder}
                  />
                </FormControl>
                {fieldState.error ? null : (
                  <FormDescription>{AUTH_COPY.fields.username.hint}</FormDescription>
                )}
                <FormMessage />
              </FormItem>
            )}
          />
          <FormField
            control={form.control}
            name="password"
            render={({ field }) => (
              <FormItem>
                <FormLabel>{AUTH_COPY.fields.password.label}</FormLabel>
                <FormControl>
                  <PasswordInput
                    {...field}
                    icon={SquareUnlock02Icon}
                    autoComplete="new-password"
                    placeholder={AUTH_COPY.fields.password.placeholder}
                  />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
          <FormField
            control={form.control}
            name="confirmPassword"
            render={({ field }) => (
              <FormItem>
                <FormLabel>{AUTH_COPY.fields.confirmPassword.label}</FormLabel>
                <FormControl>
                  <PasswordInput
                    {...field}
                    icon={SquareUnlock02Icon}
                    autoComplete="new-password"
                    placeholder={AUTH_COPY.fields.confirmPassword.placeholder}
                  />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
          <div className="flex justify-center pt-2">
            <TurnstileField turnstile={turnstile} />
          </div>
          {errorMessage ? <ErrorPill>{errorMessage}</ErrorPill> : null}
          <Button
            type="submit"
            size="lg"
            disabled={!canSubmit}
            className="w-full"
            aria-describedby={submitHint ? "signup-submit-hint" : undefined}
          >
            {isSubmitting ? AUTH_COPY.signup.submitting : AUTH_COPY.signup.submit}
            {isSubmitting ? (
              <Spinner className="size-5" />
            ) : (
              <ArrowRight className="size-4" aria-hidden="true" />
            )}
          </Button>
          {submitHint ? (
            <p
              id="signup-submit-hint"
              className="text-center font-mono text-[11px] uppercase tracking-widest text-muted-foreground"
            >
              {submitHint}
            </p>
          ) : null}
        </form>
      </Form>
    </AuthCard>
  )
}
