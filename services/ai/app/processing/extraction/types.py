from dataclasses import dataclass
from time import perf_counter

from .constants import (
    DEFAULT_EDGE_TOLERANCE_RATIO,
    DEFAULT_EDGE_ZONE_RATIO,
    DEFAULT_FOLIO_MONOTONIC_RATIO,
    DEFAULT_HEADER_EDGE_ZONE_RATIO,
    DEFAULT_HEADER_REPETITION_RATIO,
    DEFAULT_REPETITION_MIN_PAGES,
)


@dataclass(frozen=True, slots=True)
class Deadline:
    _expires_at: float

    @classmethod
    def from_budget(cls, seconds: float) -> "Deadline":
        return cls(_expires_at=perf_counter() + seconds)

    def expired(self) -> bool:
        return perf_counter() >= self._expires_at


@dataclass(frozen=True, slots=True)
class ExtractionResult:
    text: str
    truncated: bool


@dataclass(frozen=True, slots=True)
class RawLines:
    lines: list[str]
    partial: bool


@dataclass(frozen=True, slots=True)
class CleaningKnobs:
    header_repetition_ratio: float = DEFAULT_HEADER_REPETITION_RATIO
    repetition_min_pages: int = DEFAULT_REPETITION_MIN_PAGES
    header_edge_zone_ratio: float = DEFAULT_HEADER_EDGE_ZONE_RATIO
    edge_zone_ratio: float = DEFAULT_EDGE_ZONE_RATIO
    edge_tolerance_ratio: float = DEFAULT_EDGE_TOLERANCE_RATIO
    folio_monotonic_ratio: float = DEFAULT_FOLIO_MONOTONIC_RATIO
