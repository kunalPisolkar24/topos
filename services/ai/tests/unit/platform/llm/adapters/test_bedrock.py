from typing import Any

import pytest
from botocore.exceptions import BotoCoreError, ClientError, ReadTimeoutError

from app.platform.llm.adapters.bedrock import BedrockAdapter
from app.platform.llm.errors import (
    ContentFilteredError,
    LLMOutputError,
    LLMRejectedError,
    LLMTimeoutError,
    LLMUnavailableError,
)
from app.platform.llm.interfaces import Completion

_MODEL = "global.anthropic.claude-haiku-5-5"


class StubConverse:
    def __init__(self, reply: Any) -> None:
        self._reply = reply
        self.calls: list[dict[str, Any]] = []

    def converse(self, **kwargs: Any) -> Any:
        self.calls.append(kwargs)
        if isinstance(self._reply, BaseException):
            raise self._reply
        return self._reply


def _adapter(reply: Any) -> tuple[BedrockAdapter, StubConverse]:
    client = StubConverse(reply)
    return BedrockAdapter(client, _MODEL), client


def _complete(adapter: BedrockAdapter) -> Completion:
    return adapter.complete("sys", "user", max_tokens=128, temperature=0.2)


def test_converse_request_shape_and_text_join() -> None:
    adapter, client = _adapter(
        {
            "stopReason": "end_turn",
            "output": {
                "message": {
                    "role": "assistant",
                    "content": [{"text": "hello "}, {"text": "world"}],
                }
            },
            "usage": {"inputTokens": 10, "outputTokens": 3},
        }
    )

    assert _complete(adapter) == Completion(
        text="hello world",
        stop_reason="end_turn",
        input_tokens=10,
        output_tokens=3,
    )
    assert client.calls == [
        {
            "modelId": _MODEL,
            "system": [{"text": "sys"}],
            "messages": [{"role": "user", "content": [{"text": "user"}]}],
            "inferenceConfig": {"maxTokens": 128, "temperature": 0.2},
        }
    ]


@pytest.mark.parametrize(
    ("reply", "error"),
    [
        (
            {
                "stopReason": "max_tokens",
                "output": {"message": {"content": [{"text": "x"}]}},
            },
            LLMOutputError,
        ),
        (
            {"stopReason": "content_filtered", "output": {"message": {"content": []}}},
            ContentFilteredError,
        ),
        (
            {
                "stopReason": "guardrail_intervened",
                "output": {"message": {"content": []}},
            },
            ContentFilteredError,
        ),
        (
            {"stopReason": "tool_use", "output": {"message": {"content": []}}},
            LLMOutputError,
        ),
    ],
)
def test_stop_reasons_map_to_errors(reply: Any, error: type[Exception]) -> None:
    adapter, _ = _adapter(reply)
    with pytest.raises(error):
        _complete(adapter)


@pytest.mark.parametrize(
    ("code", "error"),
    [
        ("ThrottlingException", LLMUnavailableError),
        ("ServiceUnavailableException", LLMUnavailableError),
        ("InternalServerException", LLMUnavailableError),
        ("ModelTimeoutException", LLMTimeoutError),
        ("ValidationException", LLMRejectedError),
        ("AccessDeniedException", LLMRejectedError),
        ("ResourceNotFoundException", LLMRejectedError),
        ("SomethingNew", LLMRejectedError),
    ],
)
def test_client_error_codes_map_to_provider_errors(
    code: str, error: type[Exception]
) -> None:
    exc = ClientError({"Error": {"Code": code, "Message": "boom"}}, "Converse")
    adapter, _ = _adapter(exc)
    with pytest.raises(error):
        _complete(adapter)


def test_read_timeout_maps_to_timeout() -> None:
    adapter, _ = _adapter(ReadTimeoutError(endpoint_url="http://localhost:4566"))
    with pytest.raises(LLMTimeoutError):
        _complete(adapter)


def test_connection_failure_maps_to_unavailable() -> None:
    adapter, _ = _adapter(
        BotoCoreError(error_code="ConnectTimeout", error_message="down")
    )
    with pytest.raises(LLMUnavailableError):
        _complete(adapter)
