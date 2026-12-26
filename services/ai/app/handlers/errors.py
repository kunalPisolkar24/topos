"""Transport-level refusals raised by controllers and settled at the edge."""

from ..observability.types import RejectionReason


class TransportRejection(Exception):
    def __init__(self, reason: RejectionReason, status_code: int, detail: str) -> None:
        super().__init__(detail)
        self.reason = reason
        self.status_code = status_code
        self.detail = detail
