"use client"

import type { CSSProperties } from "react"

import { Trash2 } from "lucide-react"

import {
  AlertDialog,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog"
import { Button } from "@/components/ui/button"
import {
  Drawer,
  DrawerClose,
  DrawerContent,
  DrawerDescription,
  DrawerFooter,
  DrawerHeader,
  DrawerTitle,
} from "@/components/ui/drawer"
import { Spinner } from "@/components/ui/spinner"
import { useDeleteChatDialog } from "@/features/chat/hooks/actions/use-delete-chat-dialog"
import { displayTitle } from "@/features/chat/utils/chat/display-title"

import type { DeleteChatDialogProps } from "./interfaces"
import { DialogError } from "./dialog-error"

export function DeleteChatDialog({
  chat,
  isPending,
  errorMessage,
  onClose,
  onConfirm,
}: DeleteChatDialogProps) {
  const { isMobile, handleOpenChange } = useDeleteChatDialog({ isPending, onClose })

  const description = (
    <>“{displayTitle(chat.title)}” would be deleted permanently and can’t be undone.</>
  )

  const error = <DialogError message={errorMessage} isMobile={isMobile} />

  const confirmButton = (
    <Button
      type="button"
      variant="destructive"
      onClick={onConfirm}
      disabled={isPending}
    >
      <Trash2 className="size-4" aria-hidden="true" />
      {isPending ? "Deleting..." : "Delete"}
      {isPending ? <Spinner /> : null}
    </Button>
  )

  if (isMobile) {
    return (
      <Drawer open showSwipeHandle onOpenChange={handleOpenChange}>
        <DrawerContent style={{ "--drawer-inset": "12px" } as CSSProperties}>
          <DrawerHeader>
            <DrawerTitle>Delete this chat?</DrawerTitle>
            <DrawerDescription>{description}</DrawerDescription>
          </DrawerHeader>

          {error}

          <DrawerFooter>
            {confirmButton}
            <DrawerClose
              render={
                <Button type="button" variant="outline" disabled={isPending} />
              }
            >
              Cancel
            </DrawerClose>
          </DrawerFooter>
        </DrawerContent>
      </Drawer>
    )
  }

  return (
    <AlertDialog open onOpenChange={handleOpenChange}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>Delete this chat?</AlertDialogTitle>
          <AlertDialogDescription>{description}</AlertDialogDescription>
        </AlertDialogHeader>

        {error}

        <AlertDialogFooter className="flex-row flex-wrap">
          {confirmButton}
          <AlertDialogCancel disabled={isPending}>Cancel</AlertDialogCancel>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  )
}
