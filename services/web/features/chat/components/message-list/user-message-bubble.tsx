"use client"

import { memo } from "react"
import { m, useReducedMotion } from "framer-motion"

import type { UserMessageBubbleProps } from "./interfaces"

export const UserMessageBubble = memo(function UserMessageBubble({
  content,
}: UserMessageBubbleProps) {
  const prefersReducedMotion = useReducedMotion()

  return (
    <m.div
      initial={prefersReducedMotion ? false : { opacity: 0, y: 10 }}
      animate={{ opacity: 1, y: 0 }}
      transition={{ duration: 0.3, ease: "easeOut" }}
      className="flex justify-end"
    >
      <div className="max-w-4/5 min-w-0 rounded-2xl rounded-tr-sm border border-border/60 bg-secondary px-4 py-3 font-editorial text-sm leading-relaxed break-words whitespace-pre-wrap text-secondary-foreground shadow-sm sm:px-5">
        {content}
      </div>
    </m.div>
  )
})
