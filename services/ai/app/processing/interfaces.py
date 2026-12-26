"""The admitted-pipeline seam the HTTP handlers code against."""

from typing import Protocol

from .types import ProcessedDocument


class DocumentProcessor(Protocol):
    """One upload in, one processed document (or a typed verdict) out."""

    def process(self, document: bytes) -> ProcessedDocument: ...
