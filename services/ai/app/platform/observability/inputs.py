from __future__ import annotations

from dataclasses import dataclass
from typing import TYPE_CHECKING

if TYPE_CHECKING:
    from fastapi import FastAPI

    from ...config.settings import Settings
    from ...config.types import DeploymentEnvironment
    from .adapters.logs import LogsAdapter
    from .adapters.metrics import MetricsAdapter
    from .adapters.traces import TracesAdapter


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
