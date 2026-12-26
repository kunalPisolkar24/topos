"""Grouped construction inputs for the extraction service and its factory."""

from collections.abc import Mapping
from dataclasses import dataclass

from ..types import DocumentMime
from .constants import DEFAULT_OUTPUT_CHAR_LIMIT, DEFAULT_PROCESSING_BUDGET_SECONDS
from .interfaces import DocumentExtractionStrategy
from .types import CleaningKnobs


@dataclass(frozen=True, slots=True)
class ExtractionDependencies:
    strategies: Mapping[DocumentMime, DocumentExtractionStrategy]
    processing_budget_seconds: float
    output_char_limit: int


@dataclass(frozen=True, slots=True)
class BuildExtractionServiceInput:
    processing_budget_seconds: float = DEFAULT_PROCESSING_BUDGET_SECONDS
    output_char_limit: int = DEFAULT_OUTPUT_CHAR_LIMIT
    cleaning_knobs: CleaningKnobs | None = None
