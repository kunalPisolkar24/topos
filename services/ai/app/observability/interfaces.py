"""The app-facing seam: protocol only, no OTel imports."""

from contextlib import AbstractContextManager
from typing import Protocol

from .inputs import RecordExtractionInput, TrackExtractionInput
from .types import RejectionReason


class Observability(Protocol):
    """Exception-safe context managers, not begin/end pairs: a raise still closes the bracket."""

    def track_request(self) -> AbstractContextManager[None]:
        """Requests in flight, not successes."""
        ...

    def track_extraction(self, track: TrackExtractionInput) -> AbstractContextManager[None]: ...

    def record_rejection(self, reason: RejectionReason) -> None: ...

    def record_extraction(self, record: RecordExtractionInput) -> None: ...

    def shutdown(self) -> None: ...
