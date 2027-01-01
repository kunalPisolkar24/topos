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
import { ProfileForm } from "@/features/settings/components/profile/profile-form"
import type { ProfileDialogProps } from "@/features/settings/components/profile/interfaces"
import { useIsMobile } from "@/hooks/use-mobile"

export function ProfileDialog({
  open,
  onOpenChange,
  initialValues,
  onSubmit,
  isPending,
  errorMessage,
}: ProfileDialogProps) {
  const isMobile = useIsMobile()

  function handleOpenChange(next: boolean) {
    if (isPending) return
    onOpenChange(next)
  }

  const form = (
    <ProfileForm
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
            <DrawerTitle>Edit profile</DrawerTitle>
            <DrawerDescription>Update your public account information.</DrawerDescription>
          </DrawerHeader>
          {form}
        </DrawerContent>
      </Drawer>
    )
  }

  return (
    <Dialog open={open} onOpenChange={handleOpenChange}>
      <DialogContent showCloseButton={false} className="max-h-dvh overflow-y-auto sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>Edit profile</DialogTitle>
          <DialogDescription>Update your public account information.</DialogDescription>
        </DialogHeader>
        {form}
      </DialogContent>
    </Dialog>
  )
}
