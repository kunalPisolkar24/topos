export function progressFraction(processedChunks: number, totalChunks: number): number {
  if (totalChunks <= 0) return 0
  return Math.min(1, Math.max(0, processedChunks / totalChunks))
}
