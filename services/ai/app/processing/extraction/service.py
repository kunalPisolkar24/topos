"""The extraction registry and pipeline: budget, format, cleaning, cap — once each."""

from collections.abc import Mapping

from ..types import DocumentMime
from .cleaning import normalize
from .errors import UnreadableDocumentError
from .inputs import BuildExtractionServiceInput, ExtractionDependencies
from .interfaces import DocumentExtractionStrategy
from .strategies import (
    DocxExtractionStrategy,
    PdfExtractionStrategy,
    TextExtractionStrategy,
)
from .types import CleaningKnobs, Deadline, ExtractionResult


class DocumentExtractionService:
    """Runs the pipeline for one admitted body, keyed on the sniffed MIME."""

    def __init__(self, deps: ExtractionDependencies) -> None:
        self._strategies = deps.strategies
        self._processing_budget_seconds = deps.processing_budget_seconds
        self._output_char_limit = deps.output_char_limit

    @property
    def strategies(self) -> Mapping[DocumentMime, DocumentExtractionStrategy]:
        return self._strategies

    def extract(self, data: bytes, mime: DocumentMime) -> ExtractionResult:
        """A mime with no strategy is UnreadableDocumentError: gate and registry disagreeing."""
        deadline = Deadline.from_budget(self._processing_budget_seconds)
        strategy = self._strategies.get(mime)
        if strategy is None:
            raise UnreadableDocumentError(f"no extraction strategy claims {mime}")
        outcome = strategy.extract(data, deadline)
        text = normalize(outcome.lines)
        if len(text) > self._output_char_limit:
            return ExtractionResult(text=text[: self._output_char_limit], truncated=True)
        return ExtractionResult(text=text, truncated=outcome.partial)


def build_default_extraction_service(
    build: BuildExtractionServiceInput,
) -> DocumentExtractionService:
    return DocumentExtractionService(
        ExtractionDependencies(
            strategies={
                DocumentMime.PDF: PdfExtractionStrategy(build.cleaning_knobs or CleaningKnobs()),
                DocumentMime.DOCX: DocxExtractionStrategy(),
                DocumentMime.TEXT: TextExtractionStrategy(),
            },
            processing_budget_seconds=build.processing_budget_seconds,
            output_char_limit=build.output_char_limit,
        )
    )
