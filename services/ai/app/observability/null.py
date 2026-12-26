from collections.abc import Iterator
from contextlib import contextmanager

from .inputs import RecordExtractionInput, TrackExtractionInput
from .types import RejectionReason


class NullObservability:
    @contextmanager
    def track_request(self) -> Iterator[None]:
        yield

    @contextmanager
    def track_extraction(self, track: TrackExtractionInput) -> Iterator[None]:
        yield

    def record_rejection(self, reason: RejectionReason) -> None:
        pass

    def record_extraction(self, record: RecordExtractionInput) -> None:
        pass

    def shutdown(self) -> None:
        pass
