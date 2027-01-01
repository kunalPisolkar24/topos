"use client"

import type { CSSProperties } from "react"

import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import {
  Drawer,
  DrawerContent,
  DrawerDescription,
  DrawerHeader,
  DrawerTitle,
} from "@/components/ui/drawer"
import { PaymentAddressForm } from "@/features/settings/components/billing/payment-address/payment-address-form"
import type { PaymentAddressDialogProps } from "@/features/settings/components/billing/payment-address/interfaces"
import { useIsMobile } from "@/hooks/use-mobile"

export function PaymentAddressDialog({
  open,
  onOpenChange,
  initialValues,
  onSubmit,
  isPending,
  errorMessage,
}: PaymentAddressDialogProps) {
  const isMobile = useIsMobile()

  function handleOpenChange(next: boolean) {
    if (isPending) return
    onOpenChange(next)
  }

  const form = (
    <PaymentAddressForm
      initialValues={initialValues}
      onSubmit={onSubmit}
      onCancel={() => onOpenChange(false)}
      isPending={isPending}
      errorMessage={errorMessage}
      isMobile={isMobile ?? false}
    />
  )

  if (isMobile) {
    return (
      <Drawer open={open} showSwipeHandle onOpenChange={handleOpenChange}>
        <DrawerContent style={{ "--drawer-inset": "12px" } as CSSProperties}>
          <DrawerHeader>
            <DrawerTitle>Update payment address</DrawerTitle>
            <DrawerDescription>
              Address used for subscription billing.
            </DrawerDescription>
          </DrawerHeader>
          {form}
        </DrawerContent>
      </Drawer>
    )
  }

  return (
    <Dialog open={open} onOpenChange={handleOpenChange}>
      <DialogContent
        showCloseButton={false}
        className="max-h-dvh overflow-y-auto sm:max-w-lg"
      >
        <DialogHeader>
          <DialogTitle>Update payment address</DialogTitle>
          <DialogDescription>
            Address used for subscription billing.
          </DialogDescription>
        </DialogHeader>
        {form}
      </DialogContent>
    </Dialog>
  )
}
