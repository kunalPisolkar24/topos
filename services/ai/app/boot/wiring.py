from botocore.config import Config

from ..config import AWSClientFactory, ConfigFactory, Settings
from ..config.types import DeploymentEnvironment
from ..platform.llm import BedrockLLM
from ..platform.llm.interfaces import LLMProvider


def resolve_settings(flick: DeploymentEnvironment) -> Settings:
    return Settings.from_provider(ConfigFactory.create(flick))


def build_llm(settings: Settings) -> LLMProvider:
    factory = AWSClientFactory(
        settings.aws_region, endpoint_url=settings.aws_endpoint_url
    )
    config = Config(
        connect_timeout=10,
        read_timeout=settings.bedrock_timeout_seconds,
        retries={"max_attempts": 3, "mode": "standard"},
    )
    client = factory.create_client("bedrock-runtime", config=config)
    return BedrockLLM(client, settings.bedrock_model_id)
