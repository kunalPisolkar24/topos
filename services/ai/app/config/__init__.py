"""The config plane: typed contract plus adapters, split across submodules."""

from .adapters.dotenv import DotEnvAdapter
from .adapters.parameters import ParameterStoreAdapter
from .adapters.secrets_manager import SecretsManagerAdapter
from .errors import ConfigError, ConfigFetchError, DotEnvError
from .factories.aws_client_factory import AWSClientFactory
from .factories.config_factory import ConfigFactory
from .interfaces import AwsPlane, ConfigProvider
from .provider import DevConfig, ProdConfig
from .settings import Settings, deployment_flick
from .types import DeploymentEnvironment

__all__ = [
    "AWSClientFactory",
    "AwsPlane",
    "ConfigError",
    "ConfigFactory",
    "ConfigFetchError",
    "ConfigProvider",
    "DeploymentEnvironment",
    "DevConfig",
    "DotEnvAdapter",
    "DotEnvError",
    "ParameterStoreAdapter",
    "ProdConfig",
    "SecretsManagerAdapter",
    "Settings",
    "deployment_flick",
]
