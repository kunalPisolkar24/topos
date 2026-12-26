from contextlib import AbstractContextManager
from typing import Protocol

from .inputs import RecordExtractionInput, TrackExtractionInput
from .types import RejectionReason


class Observability(Protocol):
    def track_request(self) -> AbstractContextManager[None]:
        ...

    def track_extraction(self, track: TrackExtractionInput) -> AbstractContextManager[None]: ...

    def record_rejection(self, reason: RejectionReason) -> None: ...

    def record_extraction(self, record: RecordExtractionInput) -> None: ...

    def shutdown(self) -> None: ...
