"use client"

import type { CSSProperties } from "react"

import { Save } from "lucide-react"

import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import {
  Drawer,
  DrawerContent,
  DrawerDescription,
  DrawerFooter,
  DrawerHeader,
  DrawerTitle,
} from "@/components/ui/drawer"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Spinner } from "@/components/ui/spinner"
import { MAX_CHAT_TITLE_LENGTH } from "@/features/chat/constants"
import { useRenameChatDialog } from "@/features/chat/hooks/actions/use-rename-chat-dialog"
import { RENAME_CHAT_TITLE_INPUT_MAX_LENGTH } from "../constants"
import type { RenameChatDialogProps } from "./interfaces"
import { DialogError } from "./dialog-error"

export function RenameChatDialog({
  chat,
  isPending,
  errorMessage,
  onClose,
  onSubmit,
}: RenameChatDialogProps) {
  const {
    isMobile,
    draftTitle,
    titleCount,
    canSubmit,
    handleTitleChange,
    handleTitleFocus,
    handleSubmit,
    handleOpenChange,
  } = useRenameChatDialog({ chat, isPending, onClose, onSubmit })

  const titleField = (
    <div className={isMobile ? "grid gap-2 px-6" : "grid gap-2"}>
      <Label htmlFor="rename-chat-title">Title</Label>
      <Input
        id="rename-chat-title"
        value={draftTitle}
        onChange={handleTitleChange}
        onFocus={handleTitleFocus}
        autoFocus
        disabled={isPending}
        maxLength={RENAME_CHAT_TITLE_INPUT_MAX_LENGTH}
        aria-describedby="rename-chat-title-hint"
      />
      <p id="rename-chat-title-hint" className="text-xs text-muted-foreground">
        {titleCount}/{MAX_CHAT_TITLE_LENGTH}
      </p>
    </div>
  )

  const error = <DialogError message={errorMessage} isMobile={isMobile} />

  const footerButtons = (
    <>
      <Button type="submit" variant="brand" size="compact" disabled={!canSubmit}>
        <Save className="size-5" aria-hidden="true" />
        <span className="inline-block translate-y-0.5">
          {isPending ? "Saving..." : "Save"}
        </span>
        {isPending ? <Spinner /> : null}
      </Button>
      <Button
        type="button"
        variant="outline"
        onClick={onClose}
        disabled={isPending}
      >
        Cancel
      </Button>
    </>
  )

  if (isMobile) {
    return (
      <Drawer open showSwipeHandle onOpenChange={handleOpenChange}>
        <DrawerContent style={{ "--drawer-inset": "12px" } as CSSProperties}>
          <form
            onSubmit={handleSubmit}
            className="flex min-h-0 flex-1 flex-col gap-5"
          >
            <DrawerHeader>
              <DrawerTitle>Rename chat</DrawerTitle>
              <DrawerDescription>
                Pick a new title for this chat. It shows in your chat history.
              </DrawerDescription>
            </DrawerHeader>

            {titleField}
            {error}

            <DrawerFooter>{footerButtons}</DrawerFooter>
          </form>
        </DrawerContent>
      </Drawer>
    )
  }

  return (
    <Dialog open onOpenChange={handleOpenChange}>
      <DialogContent showCloseButton={false}>
        <form onSubmit={handleSubmit} className="grid gap-4">
          <DialogHeader>
            <DialogTitle>Rename chat</DialogTitle>
            <DialogDescription>
              Pick a new title for this chat. It shows in your chat history.
            </DialogDescription>
          </DialogHeader>

          {titleField}
          {error}

          <DialogFooter className="flex-row flex-wrap">{footerButtons}</DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
