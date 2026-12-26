from dataclasses import dataclass

from ..types import DocumentMime


@dataclass(frozen=True, slots=True)
class ValidationOutcome:
    mime: DocumentMime
