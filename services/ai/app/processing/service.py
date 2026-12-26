"""The admitted pipeline in one call: admission, extraction, verdict recordings."""

import time

from ..observability.inputs import RecordExtractionInput, TrackExtractionInput
from ..observability.types import ExtractionOutcome, RejectionReason
from .extraction.errors import BudgetExhaustedError, UnreadableDocumentError
from .inputs import ProcessingDependencies
from .types import DocumentMime, ProcessedDocument
from .validation.errors import CorruptDocumentError, TooLargeError, UnsupportedTypeError


class DocumentProcessingService:
    """Runs admission then extraction for one upload, folding each verdict onto the seam."""

    def __init__(self, deps: ProcessingDependencies) -> None:
        self._validation = deps.validation
        self._extraction = deps.extraction
        self._observability = deps.observability

    def process(self, document: bytes) -> ProcessedDocument:
        """A typed verdict both folds onto the seam and stops the pipeline; the route maps it onto HTTP."""
        mime = self._admit(document)
        started = time.perf_counter()
        with self._observability.track_extraction(
            TrackExtractionInput(mime_type=mime, document_size_bytes=len(document))
        ):
            try:
                result = self._extraction.extract(document, mime)
            except BudgetExhaustedError:
                self._observability.record_extraction(
                    RecordExtractionInput(
                        mime_type=mime,
                        outcome=ExtractionOutcome.TIMEOUT,
                        duration_seconds=time.perf_counter() - started,
                    )
                )
                raise
            except UnreadableDocumentError:
                self._observability.record_extraction(
                    RecordExtractionInput(
                        mime_type=mime,
                        outcome=ExtractionOutcome.UNREADABLE,
                        duration_seconds=time.perf_counter() - started,
                    )
                )
                raise
            self._observability.record_extraction(
                RecordExtractionInput(
                    mime_type=mime,
                    outcome=ExtractionOutcome.TRUNCATED if result.truncated else ExtractionOutcome.OK,
                    duration_seconds=time.perf_counter() - started,
                )
            )
        return ProcessedDocument(mime=mime, text=result.text, truncated=result.truncated)

    def _admit(self, document: bytes) -> DocumentMime:
        try:
            outcome = self._validation.validate(document)
        except UnsupportedTypeError:
            self._observability.record_rejection(RejectionReason.UNSUPPORTED_TYPE)
            raise
        except TooLargeError:
            self._observability.record_rejection(RejectionReason.TOO_LARGE)
            raise
        except CorruptDocumentError:
            self._observability.record_rejection(RejectionReason.CORRUPT)
            raise
        return outcome.mime
