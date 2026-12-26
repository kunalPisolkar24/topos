"""The disabled realization: zero SDK objects, one code path at the call sites."""

from collections.abc import Iterator
from contextlib import contextmanager

from .inputs import RecordExtractionInput, TrackExtractionInput
from .types import RejectionReason


class NullObservability:
    """Zero SDK objects: the route keeps one code path with no endpoint branches."""

    @contextmanager
    def track_request(self) -> Iterator[None]:
        yield

    @contextmanager
    def track_extraction(self, track: TrackExtractionInput) -> Iterator[None]:
        yield  # no span exists to open when nothing is installed

    def record_rejection(self, reason: RejectionReason) -> None:
        pass

    def record_extraction(self, record: RecordExtractionInput) -> None:
        pass

    def shutdown(self) -> None:
        pass
