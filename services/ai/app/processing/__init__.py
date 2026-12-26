"""The admitted pipeline: admission then extraction behind one service; a leaf package."""

from .extraction.errors import BudgetExhaustedError, UnreadableDocumentError
from .extraction.inputs import BuildExtractionServiceInput
from .extraction.service import (
    DocumentExtractionService,
    build_default_extraction_service,
)
from .extraction.types import CleaningKnobs
from .inputs import ProcessingDependencies
from .interfaces import DocumentProcessor
from .service import DocumentProcessingService
from .types import DocumentMime, ProcessedDocument
from .validation.errors import (
    CorruptDocumentError,
    TooLargeError,
    UnsupportedTypeError,
)
from .validation.inputs import BuildValidationServiceInput
from .validation.service import DocumentValidationService, build_default_service

__all__ = [
    "BudgetExhaustedError",
    "BuildExtractionServiceInput",
    "BuildValidationServiceInput",
    "CleaningKnobs",
    "CorruptDocumentError",
    "DocumentExtractionService",
    "DocumentMime",
    "DocumentProcessingService",
    "DocumentProcessor",
    "DocumentValidationService",
    "ProcessedDocument",
    "ProcessingDependencies",
    "TooLargeError",
    "UnreadableDocumentError",
    "UnsupportedTypeError",
    "build_default_extraction_service",
    "build_default_service",
]
