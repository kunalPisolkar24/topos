from typing import Protocol

from .types import ProcessedDocument


class DocumentProcessor(Protocol):
    def process(self, document: bytes) -> ProcessedDocument: ...
