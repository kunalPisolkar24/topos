import type {
  AnalysisHighlightSpan,
  HighlightedTextSegment,
} from "@/features/chat/interfaces"

function normalizeHighlights(
  sourceText: string,
  highlights: AnalysisHighlightSpan[]
): AnalysisHighlightSpan[] {
  return [...highlights]
    .sort((left, right) => left.charStart - right.charStart)
    .flatMap((highlight): AnalysisHighlightSpan[] => {
      const charStart = Math.max(0, Math.min(sourceText.length, highlight.charStart))
      const charEnd = Math.max(charStart, Math.min(sourceText.length, highlight.charEnd))

      if (charEnd <= charStart) return []

      return [{ ...highlight, charStart, charEnd }]
    })
}

function pushHighlightedSegments(
  segments: HighlightedTextSegment[],
  highlight: AnalysisHighlightSpan,
  text: string,
) {
  text.split(/(\r\n|\n|\r)/).forEach((part, index) => {
    if (!part) return

    if (index % 2 === 1 || part.trim() === "") {
      segments.push({ text: part, tone: "plain" })
      return
    }

    const leadingWhitespace = part.match(/^\s+/)?.[0] ?? ""
    const withoutLeading = part.slice(leadingWhitespace.length)
    const trailingWhitespace = withoutLeading.match(/\s+$/)?.[0] ?? ""
    const core = trailingWhitespace
      ? withoutLeading.slice(0, -trailingWhitespace.length)
      : withoutLeading

    if (leadingWhitespace) {
      segments.push({ text: leadingWhitespace, tone: "plain" })
    }
    segments.push({ text: core, tone: highlight.label, aiConfidence: highlight.aiConfidence })
    if (trailingWhitespace) {
      segments.push({ text: trailingWhitespace, tone: "plain" })
    }
  })
}

export function buildHighlightedTextSegments(
  sourceText: string,
  highlights: AnalysisHighlightSpan[]
): HighlightedTextSegment[] {
  if (!sourceText) return []

  const segments: HighlightedTextSegment[] = []
  let cursor = 0

  for (const highlight of normalizeHighlights(sourceText, highlights)) {
    if (highlight.charStart > cursor) {
      segments.push({
        text: sourceText.slice(cursor, highlight.charStart),
        tone: "plain",
      })
    }

    const start = Math.max(cursor, highlight.charStart)
    const end = Math.max(start, highlight.charEnd)

    if (end > start) {
      pushHighlightedSegments(segments, highlight, sourceText.slice(start, end))
      cursor = end
    }
  }

  if (cursor < sourceText.length) {
    segments.push({ text: sourceText.slice(cursor), tone: "plain" })
  }

  return segments.filter((segment) => segment.text.length > 0)
}
