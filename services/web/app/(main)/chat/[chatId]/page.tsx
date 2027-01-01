import { Suspense } from "react"

import type { Metadata } from "next"

import { ChatView } from "@/features/chat/components/chat-view"

export const metadata: Metadata = {
  title: "Chat | Detect AI",
  description: "Analyze text with Spark and Flare models",
}

async function ChatSessionPage({ params }: { params: Promise<{ chatId: string }> }) {
  const { chatId } = await params
  return <ChatView key={chatId} chatId={chatId} />
}

export default function ChatSessionRoute({
  params,
}: {
  params: Promise<{ chatId: string }>
}) {
  return (
    <Suspense fallback={null}>
      <ChatSessionPage params={params} />
    </Suspense>
  )
}
