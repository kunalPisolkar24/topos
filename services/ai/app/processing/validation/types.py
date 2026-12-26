"""The admission outcome type."""

from dataclasses import dataclass

from ..types import DocumentMime


@dataclass(frozen=True, slots=True)
class ValidationOutcome:
    """The sniffed canonical MIME; declared Content-Type and filename never vote."""

    mime: DocumentMime
