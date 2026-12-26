"""Grouped inputs for the observability seam, its service, and its factory."""

from __future__ import annotations

from dataclasses import dataclass
from typing import TYPE_CHECKING

from .types import ExtractionOutcome

if TYPE_CHECKING:
    from fastapi import FastAPI

    from ..config.settings import Settings
    from ..config.types import DeploymentEnvironment
    from .adapters import LogsAdapter, MetricsAdapter, TracesAdapter


@dataclass(frozen=True, slots=True)
class TrackExtractionInput:
    mime_type: str
    document_size_bytes: int


@dataclass(frozen=True, slots=True)
class RecordExtractionInput:
    mime_type: str
    outcome: ExtractionOutcome
    duration_seconds: float


@dataclass(frozen=True, slots=True)
class ObservabilityDependencies:
    traces: TracesAdapter
    metrics: MetricsAdapter
    logs: LogsAdapter


@dataclass(frozen=True, slots=True)
class BuildObservabilityInput:
    settings: Settings
    app: FastAPI
    flick: DeploymentEnvironment
