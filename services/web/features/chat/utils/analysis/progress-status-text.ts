export function progressStatusText(processedChunks: number, totalChunks: number): string {
  if (totalChunks === 0) return "Starting analysis…"
  if (processedChunks === 0) return `Preparing ${totalChunks} chunks…`
  if (processedChunks < totalChunks) {
    return `Analyzing chunk ${processedChunks} of ${totalChunks}…`
  }
  return "Finalizing analysis…"
}
