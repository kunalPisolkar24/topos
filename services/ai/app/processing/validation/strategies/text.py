"""TXT admission: decodability is the only credential."""

from ...types import DocumentMime
from ..types import ValidationOutcome


class TextValidationStrategy:
    def validate(self, data: bytes) -> ValidationOutcome | None:
        try:
            data.decode("utf-8")
        except UnicodeDecodeError:
            return None
        return ValidationOutcome(mime=DocumentMime.TEXT)
