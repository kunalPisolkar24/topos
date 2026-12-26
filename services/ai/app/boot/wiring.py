from ..config import ConfigFactory, Settings
from ..config.types import DeploymentEnvironment


def resolve_settings(flick: DeploymentEnvironment) -> Settings:
    return Settings.from_provider(ConfigFactory.create(flick))
