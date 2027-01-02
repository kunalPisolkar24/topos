import { ArrowLeft } from "lucide-react"

import { TextLink } from "@/components/ui/text-link"

import type { AuthFooterProps } from "./interfaces"

export function AuthFooter({ label, href }: AuthFooterProps) {
  return (
    <div className="bg-surface px-6 py-4 text-center">
      <TextLink href={href}>
        <ArrowLeft className="size-3" aria-hidden="true" />
        {label}
      </TextLink>
    </div>
  )
}
