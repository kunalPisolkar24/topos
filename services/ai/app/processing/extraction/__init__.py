"""Admitted bytes to cleaned, capped text; a framework-free leaf package."""

from .constants import (
    DEFAULT_EDGE_TOLERANCE_RATIO,
    DEFAULT_EDGE_ZONE_RATIO,
    DEFAULT_FOLIO_MONOTONIC_RATIO,
    DEFAULT_HEADER_EDGE_ZONE_RATIO,
    DEFAULT_HEADER_REPETITION_RATIO,
    DEFAULT_OUTPUT_CHAR_LIMIT,
    DEFAULT_PROCESSING_BUDGET_SECONDS,
    DEFAULT_REPETITION_MIN_PAGES,
)
from .errors import BudgetExhaustedError, ExtractionError, UnreadableDocumentError
from .inputs import BuildExtractionServiceInput, ExtractionDependencies
from .interfaces import DocumentExtractionStrategy, DocumentExtractor
from .service import DocumentExtractionService, build_default_extraction_service
from .types import CleaningKnobs, Deadline, ExtractionResult, RawLines

__all__ = [
    "DEFAULT_EDGE_TOLERANCE_RATIO",
    "DEFAULT_EDGE_ZONE_RATIO",
    "DEFAULT_FOLIO_MONOTONIC_RATIO",
    "DEFAULT_HEADER_EDGE_ZONE_RATIO",
    "DEFAULT_HEADER_REPETITION_RATIO",
    "DEFAULT_OUTPUT_CHAR_LIMIT",
    "DEFAULT_PROCESSING_BUDGET_SECONDS",
    "DEFAULT_REPETITION_MIN_PAGES",
    "BudgetExhaustedError",
    "BuildExtractionServiceInput",
    "CleaningKnobs",
    "Deadline",
    "DocumentExtractionService",
    "DocumentExtractionStrategy",
    "DocumentExtractor",
    "ExtractionDependencies",
    "ExtractionError",
    "ExtractionResult",
    "RawLines",
    "UnreadableDocumentError",
    "build_default_extraction_service",
]
