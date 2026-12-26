from dataclasses import dataclass
from enum import StrEnum


class DocumentMime(StrEnum):
    PDF = "application/pdf"
    DOCX = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
    TEXT = "text/plain"


@dataclass(frozen=True, slots=True)
class ProcessedDocument:
    mime: DocumentMime
    text: str
    truncated: bool
