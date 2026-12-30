import os

from .factories.config_factory import ConfigFactory
from .settings import Settings
from .types import DeploymentEnvironment


def deployment_flick() -> DeploymentEnvironment:
    raw = os.environ.get("ENV_TYPE", "").strip().lower()
    if raw in ("", "dev"):
        return DeploymentEnvironment.DEV
    if raw == "prod":
        return DeploymentEnvironment.PROD
    raise ValueError(f"ENV_TYPE must be 'dev' or 'prod', got {raw!r}")


def load() -> tuple[DeploymentEnvironment, Settings]:
    flick = deployment_flick()
    return flick, Settings.from_provider(ConfigFactory.create(flick))
