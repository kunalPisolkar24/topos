"use client"

import { useState } from "react";
import type { CSSProperties, ReactElement } from "react";

import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from "@/components/ui/alert-dialog";
import { Button } from "@/components/ui/button";
import {
  Drawer,
  DrawerClose,
  DrawerContent,
  DrawerDescription,
  DrawerFooter,
  DrawerHeader,
  DrawerTitle,
  DrawerTrigger,
} from "@/components/ui/drawer";
import { Spinner } from "@/components/ui/spinner";
import { useIsMobile } from "@/hooks/use-mobile";

export interface ConfirmActionDialogProps {
  trigger: ReactElement;
  title: string;
  description: string;
  actionLabel: string;
  pendingLabel: string;
  isPending: boolean;
  onConfirm: () => void;
}

export function ConfirmActionDialog({
  trigger,
  title,
  description,
  actionLabel,
  pendingLabel,
  isPending,
  onConfirm,
}: ConfirmActionDialogProps) {
  const isMobile = useIsMobile();
  const [open, setOpen] = useState(false);

  function handleOpenChange(nextOpen: boolean) {
    if (!nextOpen && isPending) return;
    setOpen(nextOpen);
  }

  if (isMobile) {
    return (
      <Drawer open={open} showSwipeHandle onOpenChange={handleOpenChange}>
        <DrawerTrigger render={trigger} />
        <DrawerContent style={{ "--drawer-inset": "12px" } as CSSProperties}>
          <DrawerHeader>
            <DrawerTitle>{title}</DrawerTitle>
            <DrawerDescription>{description}</DrawerDescription>
          </DrawerHeader>
          <DrawerFooter>
            <Button type="button" variant="destructive" disabled={isPending} onClick={onConfirm}>
              {isPending ? pendingLabel : actionLabel}
              {isPending ? <Spinner /> : null}
            </Button>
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
    );
  }

  return (
    <AlertDialog>
      <AlertDialogTrigger render={trigger} />
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{title}</AlertDialogTitle>
          <AlertDialogDescription>{description}</AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogAction variant="destructive" disabled={isPending} onClick={onConfirm}>
            {isPending ? pendingLabel : actionLabel}
            {isPending ? <Spinner /> : null}
          </AlertDialogAction>
          <AlertDialogCancel disabled={isPending}>Cancel</AlertDialogCancel>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
