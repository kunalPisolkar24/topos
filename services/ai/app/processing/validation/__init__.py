"""Upload admission: strategies, shared vocabulary, bound defaults; a leaf package."""

from .constants import (
    DEFAULT_DOCX_MAX_UNCOMPRESSED_BYTES,
    DEFAULT_MAX_PDF_PAGES,
    DEFAULT_UPLOAD_LIMIT_BYTES,
)
from .errors import (
    CorruptDocumentError,
    DocumentValidationError,
    TooLargeError,
    UnsupportedTypeError,
)
from .inputs import BuildValidationServiceInput
from .interfaces import DocumentValidationStrategy, DocumentValidator
from .service import DocumentValidationService, build_default_service
from .types import ValidationOutcome

__all__ = [
    "DEFAULT_DOCX_MAX_UNCOMPRESSED_BYTES",
    "DEFAULT_MAX_PDF_PAGES",
    "DEFAULT_UPLOAD_LIMIT_BYTES",
    "BuildValidationServiceInput",
    "CorruptDocumentError",
    "DocumentValidationError",
    "DocumentValidationService",
    "DocumentValidationStrategy",
    "DocumentValidator",
    "TooLargeError",
    "UnsupportedTypeError",
    "ValidationOutcome",
    "build_default_service",
]
