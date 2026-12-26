"""The extraction seams: per-format strategies and the registry service."""

from typing import Protocol

from ..types import DocumentMime
from .types import Deadline, ExtractionResult, RawLines


class DocumentExtractionStrategy(Protocol):
    """Raw ordered lines out; cleaning and the cap never run in a strategy."""

    def extract(self, data: bytes, deadline: Deadline) -> RawLines: ...


class DocumentExtractor(Protocol):
    """The extraction service surface the pipeline codes against."""

    def extract(self, data: bytes, mime: DocumentMime) -> ExtractionResult: ...
