from typing import Protocol

from ..types import DocumentMime
from .types import Deadline, ExtractionResult, RawLines


class DocumentExtractionStrategy(Protocol):
    def extract(self, data: bytes, deadline: Deadline) -> RawLines: ...


class DocumentExtractor(Protocol):
    def extract(self, data: bytes, mime: DocumentMime) -> ExtractionResult: ...
