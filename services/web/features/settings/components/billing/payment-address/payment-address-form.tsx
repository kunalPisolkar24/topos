"use client"

import { zodResolver } from "@hookform/resolvers/zod"
import { Save } from "lucide-react"
import { useForm } from "react-hook-form"

import { Button } from "@/components/ui/button"
import { DialogFooter } from "@/components/ui/dialog"
import { DrawerFooter } from "@/components/ui/drawer"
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
import type { PaymentAddressFormProps } from "@/features/settings/components/billing/payment-address/interfaces"
import { PaymentAddressCountrySelect } from "@/features/settings/components/billing/payment-address/payment-address-country-select"
import { PaymentAddressFormSchema } from "@/features/settings/schemas/payment-address-form"

export function PaymentAddressForm({
  initialValues,
  onSubmit,
  onCancel,
  isPending,
  errorMessage,
  isMobile,
}: PaymentAddressFormProps) {
  const form = useForm({
    resolver: zodResolver(PaymentAddressFormSchema),
    defaultValues: initialValues,
    mode: "onBlur",
  })

  const fields = (
    <>
      <FormField
        control={form.control}
        name="firstLine"
        render={({ field }) => (
          <FormItem>
            <FormLabel>Address line 1</FormLabel>
            <FormControl>
              <Input {...field} autoComplete="address-line1" disabled={isPending} />
            </FormControl>
            <FormMessage />
          </FormItem>
        )}
      />
      <FormField
        control={form.control}
        name="secondLine"
        render={({ field }) => (
          <FormItem>
            <FormLabel>Address line 2 (optional)</FormLabel>
            <FormControl>
              <Input {...field} autoComplete="address-line2" disabled={isPending} />
            </FormControl>
            <FormMessage />
          </FormItem>
        )}
      />

      <div className="grid gap-4 sm:grid-cols-2">
        <FormField
          control={form.control}
          name="city"
          render={({ field }) => (
            <FormItem>
              <FormLabel>City</FormLabel>
              <FormControl>
                <Input {...field} autoComplete="address-level2" disabled={isPending} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />
        <FormField
          control={form.control}
          name="region"
          render={({ field }) => (
            <FormItem>
              <FormLabel>Region / State</FormLabel>
              <FormControl>
                <Input {...field} autoComplete="address-level1" disabled={isPending} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />
      </div>

      <div className="grid gap-4 sm:grid-cols-2">
        <FormField
          control={form.control}
          name="postalCode"
          render={({ field }) => (
            <FormItem>
              <FormLabel>Postal code</FormLabel>
              <FormControl>
                <Input {...field} autoComplete="postal-code" disabled={isPending} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />
        <FormField
          control={form.control}
          name="countryCode"
          render={({ field }) => (
            <FormItem>
              <FormLabel>Country</FormLabel>
              <FormControl>
                <PaymentAddressCountrySelect
                  value={field.value}
                  onChange={field.onChange}
                  disabled={isPending}
                />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />
      </div>

      {errorMessage ? <ErrorPill className="sm:w-fit">{errorMessage}</ErrorPill> : null}
    </>
  )

  const footerButtons = (
    <>
      <Button type="submit" variant="brand" size="compact" disabled={isPending}>
        <Save className="size-5" aria-hidden="true" />
        <span className="inline-block translate-y-0.5">
          {isPending ? "Saving..." : "Save"}
        </span>
        {isPending ? <Spinner /> : null}
      </Button>
      <Button type="button" variant="outline" onClick={onCancel} disabled={isPending}>
        Cancel
      </Button>
    </>
  )

  return (
    <Form {...form}>
      <form
        onSubmit={form.handleSubmit(onSubmit)}
        className={isMobile ? "flex min-h-0 flex-1 flex-col" : "space-y-4"}
      >
        {isMobile ? (
          <div className="min-h-0 flex-1 space-y-4 overflow-y-auto px-6 pt-4 pb-4">{fields}</div>
        ) : (
          fields
        )}

        {isMobile ? (
          <DrawerFooter>{footerButtons}</DrawerFooter>
        ) : (
          <DialogFooter className="flex-row flex-wrap">{footerButtons}</DialogFooter>
        )}
      </form>
    </Form>
  )
}
