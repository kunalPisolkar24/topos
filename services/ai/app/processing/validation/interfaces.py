"""The admission seams: per-format strategies and the registry service."""

from typing import Protocol

from .types import ValidationOutcome


class DocumentValidationStrategy(Protocol):
    """Outcome or None, never a vote; the text strategy registers last."""

    def validate(self, data: bytes) -> ValidationOutcome | None: ...


class DocumentValidator(Protocol):
    """The admission service surface the pipeline codes against."""

    def validate(self, data: bytes) -> ValidationOutcome: ...
