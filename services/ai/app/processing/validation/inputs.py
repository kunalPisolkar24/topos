"""Grouped factory inputs for the admission service."""

from dataclasses import dataclass

from .constants import DEFAULT_DOCX_MAX_UNCOMPRESSED_BYTES, DEFAULT_MAX_PDF_PAGES


@dataclass(frozen=True, slots=True)
class BuildValidationServiceInput:
    max_pdf_pages: int = DEFAULT_MAX_PDF_PAGES
    docx_max_uncompressed_bytes: int = DEFAULT_DOCX_MAX_UNCOMPRESSED_BYTES
