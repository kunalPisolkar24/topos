"""The observability seam and its factory."""

from .inputs import (
    BuildObservabilityInput,
    ObservabilityDependencies,
    RecordExtractionInput,
    TrackExtractionInput,
)
from .interfaces import Observability
from .null import NullObservability
from .otel.boot import build_observability_service
from .otel.service import ObservabilityService
from .types import ExtractionOutcome, RejectionReason

__all__ = [
    "BuildObservabilityInput",
    "ExtractionOutcome",
    "NullObservability",
    "Observability",
    "ObservabilityDependencies",
    "ObservabilityService",
    "RecordExtractionInput",
    "RejectionReason",
    "TrackExtractionInput",
    "build_observability_service",
]
