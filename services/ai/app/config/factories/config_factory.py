from ..adapters.dotenv import DotEnvAdapter
from ..errors import ConfigError
from ..planes.dev_source import DevSource
from ..planes.interfaces import Source
from ..planes.prod_source import ProdSource
from ..types import DeploymentEnvironment
from .aws_client_factory import AWSClientFactory


class ConfigFactory:
    @classmethod
    def create(cls, flick: DeploymentEnvironment) -> Source:
        if flick is DeploymentEnvironment.PROD:
            factory = AWSClientFactory.from_env()
            secrets = factory.new_secrets_manager_adapter()
            parameters = factory.new_parameter_store_adapter()
            return ProdSource(parameters, secrets)
        if flick is DeploymentEnvironment.DEV:
            return DevSource(DotEnvAdapter())
        raise ConfigError(f"unknown deployment environment: {flick!r}")
