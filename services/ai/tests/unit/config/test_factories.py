import json
import sys
from types import SimpleNamespace
from typing import Any, cast

import pytest

from app.config.errors import ConfigError, ConfigFetchError
from app.config.factories.aws_client_factory import AWSClientFactory
from app.config.factories.config_factory import ConfigFactory
from app.config.planes.dev_source import DevSource
from app.config.planes.prod_source import ProdSource
from app.config.types import DeploymentEnvironment


def test_prod_wiring_builds_both_aws_planes_secrets_first(
    monkeypatch: pytest.MonkeyPatch,
) -> None:
    monkeypatch.setenv("AWS_REGION", "ap-southeast-2")
    built: list[str] = []

    class FakeSecrets:
        def get_secret_value(self, **kwargs: Any) -> dict[str, Any]:
            return {"SecretString": json.dumps({"API_KEY": "k" * 20})}

    class FakeSsm:
        def get_paginator(self, operation: str) -> Any:
            return SimpleNamespace(paginate=lambda **_kw: iter([{"Parameters": []}]))

    def fake_client(service: str) -> Any:
        built.append(service)
        return FakeSecrets() if service == "secretsmanager" else FakeSsm()

    monkeypatch.setattr(
        AWSClientFactory, "create_client", lambda self, service: fake_client(service)
    )

    source = ConfigFactory.create(DeploymentEnvironment.PROD)

    assert isinstance(source, ProdSource)
    assert built == ["secretsmanager", "ssm"]
    assert source.get("API_KEY") == "k" * 20


def test_dev_wiring_never_touches_the_aws_side(monkeypatch: pytest.MonkeyPatch) -> None:
    def not_built(*args: object, **kwargs: object) -> None:
        raise AssertionError("aws reads on the dev flick")

    monkeypatch.setattr(AWSClientFactory, "from_env", classmethod(not_built))

    assert isinstance(ConfigFactory.create(DeploymentEnvironment.DEV), DevSource)


def test_an_unknown_flick_fails_closed() -> None:
    with pytest.raises(ConfigError, match="unknown deployment environment"):
        ConfigFactory.create(cast(DeploymentEnvironment, cast(object, "staging")))


def test_from_env_fails_without_region(monkeypatch: pytest.MonkeyPatch) -> None:
    monkeypatch.delenv("AWS_REGION", raising=False)

    with pytest.raises(ConfigFetchError, match="AWS_REGION"):
        AWSClientFactory.from_env()


def test_from_env_reads_the_region(monkeypatch: pytest.MonkeyPatch) -> None:
    monkeypatch.setenv("AWS_REGION", "ap-southeast-2")

    factory = AWSClientFactory.from_env()
    assert factory._region == "ap-southeast-2"


def test_create_client_shares_the_region(monkeypatch: pytest.MonkeyPatch) -> None:
    class FakeBoto:
        def __init__(self) -> None:
            self.calls: list[tuple[str, dict[str, Any]]] = []

        def client(self, service: str, **kwargs: Any) -> str:
            self.calls.append((service, kwargs))
            return f"client:{service}"

    boto = FakeBoto()
    monkeypatch.setitem(sys.modules, "boto3", boto)
    factory = AWSClientFactory("ap-southeast-2")

    factory.create_client("ssm")
    factory.create_client("secretsmanager")

    assert boto.calls == [
        ("ssm", {"region_name": "ap-southeast-2"}),
        ("secretsmanager", {"region_name": "ap-southeast-2"}),
    ]


def test_create_client_passes_endpoint_and_config_when_set(
    monkeypatch: pytest.MonkeyPatch,
) -> None:
    class FakeBoto:
        def __init__(self) -> None:
            self.calls: list[tuple[str, dict[str, Any]]] = []

        def client(self, service: str, **kwargs: Any) -> str:
            self.calls.append((service, kwargs))
            return f"client:{service}"

    boto = FakeBoto()
    monkeypatch.setitem(sys.modules, "boto3", boto)
    factory = AWSClientFactory("ap-south-1", endpoint_url="http://localhost:4566")

    factory.create_client("bedrock-runtime", config="cfg")

    assert boto.calls == [
        (
            "bedrock-runtime",
            {
                "region_name": "ap-south-1",
                "endpoint_url": "http://localhost:4566",
                "config": "cfg",
            },
        )
    ]
