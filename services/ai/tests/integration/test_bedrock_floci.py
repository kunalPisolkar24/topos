import socket
from pathlib import Path

import boto3
import pytest
from botocore.config import Config

from app.platform.llm.adapters.bedrock import BedrockAdapter
from app.platform.llm.strategies.bedrock import BedrockStrategy

LOCAL_AWS_ADDR = ("127.0.0.1", 4566)


def _local_aws_reachable() -> bool:
    try:
        with socket.create_connection(LOCAL_AWS_ADDR, timeout=1.0):
            return True
    except OSError:
        return False


def test_bedrock_converse_round_trips_through_floci(
    tmp_path: Path, monkeypatch: pytest.MonkeyPatch
) -> None:
    if not _local_aws_reachable():
        pytest.skip("local AWS emulator not reachable on :4566")

    monkeypatch.setenv("AWS_ACCESS_KEY_ID", "test")
    monkeypatch.setenv("AWS_SECRET_ACCESS_KEY", "test")
    monkeypatch.setenv("AWS_CONFIG_FILE", str(tmp_path / "config"))
    monkeypatch.setenv("AWS_SHARED_CREDENTIALS_FILE", str(tmp_path / "credentials"))
    monkeypatch.delenv("AWS_ENDPOINT_URL_BEDROCK_RUNTIME", raising=False)
    monkeypatch.delenv("AWS_SESSION_TOKEN", raising=False)

    client = boto3.client(
        "bedrock-runtime",
        endpoint_url="http://localhost:4566",
        region_name="ap-south-1",
        config=Config(connect_timeout=5, read_timeout=30),
    )
    model_id = "global.anthropic.claude-haiku-5-5"
    llm = BedrockStrategy(BedrockAdapter(client, model_id), model_id=model_id)

    text = llm.complete(
        "You are a concise editor.",
        "Say hello in one short sentence.",
        max_tokens=64,
        temperature=0,
    )

    assert isinstance(text, str)
    assert text.strip()
