"""The extract wire DTO; field order is the response order."""

from pydantic import BaseModel

from ...processing.types import DocumentMime


class ExtractResponse(BaseModel):
    filename: str
    content_type: DocumentMime
    text_length: int
    text: str
    truncated: bool
