"""The processing vocabulary: the canonical MIME enum and the pipeline's product."""

from dataclasses import dataclass
from enum import StrEnum


class DocumentMime(StrEnum):
    """Canonical sniffed MIME vocabulary; the registry keys on it verbatim."""

    PDF = "application/pdf"
    DOCX = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
    TEXT = "text/plain"


@dataclass(frozen=True, slots=True)
class ProcessedDocument:
    """The admitted pipeline's product: the sniffed MIME plus the extract."""

    mime: DocumentMime
    text: str
    truncated: bool
