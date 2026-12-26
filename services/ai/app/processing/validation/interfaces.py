from typing import Protocol

from .types import ValidationOutcome


class DocumentValidationStrategy(Protocol):
    def validate(self, data: bytes) -> ValidationOutcome | None: ...


class DocumentValidator(Protocol):
    def validate(self, data: bytes) -> ValidationOutcome: ...
