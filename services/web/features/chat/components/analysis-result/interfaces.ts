import type {
  AnalysisHighlightSpan,
  AnalysisResult,
  AnalysisScore,
  HighlightedTextSegment,
} from "@/features/chat/interfaces"
import type { AnalysisLabel } from "@/features/chat/types"

export interface VerdictPresentation {
  borderClassName: string
  dotClassName: string
  textClassName: string
}

export interface HighlightedSegmentProps {
  segment: HighlightedTextSegment
}

export interface AnalysisResultViewProps {
  result: AnalysisResult
  sourceText: string
}

export interface AnalysisCardProps {
  result: AnalysisResult
}

export interface VerdictChipProps {
  label: AnalysisLabel
}

export interface ScoreMeterProps {
  scores: AnalysisScore
}

export interface AnalysisHighlightPanelProps {
  sourceText: string
  highlights: AnalysisHighlightSpan[]
}
