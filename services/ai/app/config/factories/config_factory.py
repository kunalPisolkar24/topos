import structlog

from ..adapters.dotenv import DotEnvAdapter
from ..adapters.parameters import ParameterStoreAdapter
from ..adapters.secrets_manager import SecretsManagerAdapter
from ..interfaces import ConfigProvider
from ..provider import DevConfig, ProdConfig
from ..types import DeploymentEnvironment
from .aws_client_factory import AWSClientFactory

logger = structlog.get_logger(__name__)


class ConfigFactory:
    @classmethod
    def create(cls, env_type: str | DeploymentEnvironment) -> ConfigProvider:
        if str(env_type).strip().lower() == "prod":
            clients = AWSClientFactory.from_env()
            secrets = SecretsManagerAdapter(clients.create_client("secretsmanager"))
            parameters = ParameterStoreAdapter(clients.create_client("ssm"))
            return ProdConfig(parameters, secrets)
        if str(env_type).strip().lower() != "dev":
            logger.warning(
                "ENV_TYPE is neither dev nor prod; booting the dev plane",
                env_type=str(env_type),
            )
        return DevConfig(DotEnvAdapter())
