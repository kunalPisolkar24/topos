"""The concrete admission strategies."""

from ..interfaces import DocumentValidationStrategy
from .docx import DocxValidationStrategy
from .pdf import PdfValidationStrategy
from .text import TextValidationStrategy

__all__ = [
    "DocumentValidationStrategy",
    "DocxValidationStrategy",
    "PdfValidationStrategy",
    "TextValidationStrategy",
]
