"use client"

import { AtSignIcon, SquareUnlock02Icon } from "@hugeicons/core-free-icons"
import { ArrowRight } from "lucide-react"

import { Button } from "@/components/ui/button"
import { Spinner } from "@/components/ui/spinner"
import { ErrorPill } from "@/components/ui/error-pill"
import {
  Form,
  FormControl,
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
import { useLoginForm } from "@/features/auth/hooks/login/use-login-form"

import type { LoginFormProps } from "./interfaces"

export function LoginForm({ callbackUrl, initialError }: LoginFormProps) {
  const { form, turnstile, handleSubmit, canSubmit, submitHint, isSubmitting, errorMessage } =
    useLoginForm()

  return (
    <AuthCard
      label={AUTH_COPY.login.label}
      title={AUTH_COPY.login.title}
      backHref={AUTH_COPY.login.backHref}
      backLabel={AUTH_COPY.login.backLabel}
      callbackUrl={callbackUrl}
    >
      {initialError && !errorMessage ? <ErrorPill>{initialError}</ErrorPill> : null}
      <Form {...form}>
        <form onSubmit={handleSubmit} className="space-y-4">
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
            name="password"
            render={({ field }) => (
              <FormItem>
                <FormLabel>{AUTH_COPY.fields.password.label}</FormLabel>
                <FormControl>
                  <PasswordInput
                    {...field}
                    icon={SquareUnlock02Icon}
                    autoComplete="current-password"
                    placeholder={AUTH_COPY.fields.password.placeholder}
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
            size="lg-text"
            disabled={!canSubmit}
            className="w-full"
            aria-describedby={submitHint ? "login-submit-hint" : undefined}
          >
            {isSubmitting ? AUTH_COPY.login.submitting : AUTH_COPY.login.submit}
            {isSubmitting ? (
              <Spinner className="size-5" />
            ) : (
              <ArrowRight className="size-5" aria-hidden="true" />
            )}
          </Button>
          {submitHint ? (
            <p
              id="login-submit-hint"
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
