import type { ChatModel } from "@/features/chat/types"

export function clampScore(value: number): number {
  return Math.min(1, Math.max(0, value))
}

export function formatPercentage(value: number): string {
  return `${Math.round(clampScore(value) * 100)}%`
}

export function getModelDisplayName(model: ChatModel): string {
  return model === "spark" ? "Spark" : "Flare"
}
