from collections.abc import Iterator
from contextlib import contextmanager
from typing import NamedTuple

from app.observability.inputs import RecordExtractionInput, TrackExtractionInput
from app.observability.types import ExtractionOutcome, RejectionReason


class ExtractionCall(NamedTuple):
    mime_type: str
    outcome: ExtractionOutcome
    duration_seconds: float


class RecordingObservability:
    def __init__(self) -> None:
        self.rejections: list[RejectionReason] = []
        self.extractions: list[ExtractionCall] = []
        self.request_brackets = 0
        self.extraction_brackets: list[tuple[str, int]] = []
        self.open_brackets = 0

    @contextmanager
    def track_request(self) -> Iterator[None]:
        self.request_brackets += 1
        self.open_brackets += 1
        try:
            yield
        finally:
            self.open_brackets -= 1

    @contextmanager
    def track_extraction(self, track: TrackExtractionInput) -> Iterator[None]:
        self.extraction_brackets.append((track.mime_type, track.document_size_bytes))
        self.open_brackets += 1
        try:
            yield
        finally:
            self.open_brackets -= 1

    def record_rejection(self, reason: RejectionReason) -> None:
        self.rejections.append(reason)

    def record_extraction(self, record: RecordExtractionInput) -> None:
        self.extractions.append(
            ExtractionCall(record.mime_type, record.outcome, record.duration_seconds)
        )

    def shutdown(self) -> None:
        return None
