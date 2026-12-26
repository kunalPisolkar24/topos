"""The wired OTel realization: boot construction and the recording service."""

from .boot import build_observability_service
from .service import ObservabilityService

__all__ = [
    "ObservabilityService",
    "build_observability_service",
]
