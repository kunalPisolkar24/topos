import os
from typing import Any

from ..adapters.parameters import ParameterStoreAdapter
from ..adapters.secrets_manager import SecretsManagerAdapter
from ..errors import ConfigFetchError


class AWSClientFactory:
    def __init__(self, region: str, endpoint_url: str | None = None) -> None:
        self._region = region
        self._endpoint_url = endpoint_url

    @classmethod
    def from_env(cls) -> "AWSClientFactory":
        region = os.environ.get("AWS_REGION", "").strip()
        if not region:
            raise ConfigFetchError(
                "the prod plane needs AWS_REGION in the environment; compose injects it from infra/environments/.env"
            )
        return cls(region)

    def new_secrets_manager_adapter(self) -> SecretsManagerAdapter:
        return SecretsManagerAdapter(self.create_client("secretsmanager"))

    def new_parameter_store_adapter(self) -> ParameterStoreAdapter:
        return ParameterStoreAdapter(self.create_client("ssm"))

    def create_client(self, service: str, *, config: Any = None) -> Any:
        import boto3

        kwargs: dict[str, Any] = {"region_name": self._region}
        if self._endpoint_url:
            kwargs["endpoint_url"] = self._endpoint_url
        if config is not None:
            kwargs["config"] = config
        return boto3.client(service, **kwargs)
