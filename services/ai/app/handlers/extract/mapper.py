"""ProcessedDocument plus upload filename onto the wire DTO."""

from ...processing.types import ProcessedDocument
from .dtos import ExtractResponse


def to_extract_response(processed: ProcessedDocument, filename: str) -> ExtractResponse:
    return ExtractResponse(
        filename=filename or "unknown",
        content_type=processed.mime,
        text_length=len(processed.text),
        text=processed.text,
        truncated=processed.truncated,
    )
