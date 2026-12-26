"""The admission service: first strategy outcome wins, a full decline names the junk."""

from .diagnosis import classify_unknown
from .errors import UnsupportedTypeError
from .inputs import BuildValidationServiceInput
from .interfaces import DocumentValidationStrategy
from .strategies import (
    DocxValidationStrategy,
    PdfValidationStrategy,
    TextValidationStrategy,
)
from .types import ValidationOutcome


class DocumentValidationService:
    def __init__(self, strategies: tuple[DocumentValidationStrategy, ...]) -> None:
        self._strategies = strategies

    @property
    def strategies(self) -> tuple[DocumentValidationStrategy, ...]:
        """The ordered registry; order is load-bearing, so it is observable."""
        return self._strategies

    def validate(self, data: bytes) -> ValidationOutcome:
        for strategy in self._strategies:
            outcome = strategy.validate(data)
            if outcome is not None:
                return outcome
        raise UnsupportedTypeError(f"unsupported document type: {classify_unknown(data)}")


def build_default_service(build: BuildValidationServiceInput) -> DocumentValidationService:
    return DocumentValidationService(
        strategies=(
            PdfValidationStrategy(max_pages=build.max_pdf_pages),
            DocxValidationStrategy(max_uncompressed_bytes=build.docx_max_uncompressed_bytes),
            TextValidationStrategy(),
        )
    )
