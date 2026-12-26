from typing import Any

import pytest
from botocore.exceptions import BotoCoreError, ClientError, ReadTimeoutError

from app.platform.llm.bedrock import BedrockLLM
from app.platform.llm.errors import (
    ContentFilteredError,
    LLMOutputError,
    LLMRejectedError,
    LLMTimeoutError,
    LLMUnavailableError,
)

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


def _provider(reply: Any) -> tuple[BedrockLLM, StubConverse]:
    client = StubConverse(reply)
    return BedrockLLM(client, _MODEL), client


def _complete(llm: BedrockLLM) -> str:
    return llm.complete("sys", "user", max_tokens=128, temperature=0.2)


def test_converse_request_shape_and_text_join() -> None:
    llm, client = _provider(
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

    assert _complete(llm) == "hello world"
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
        (
            {"stopReason": "end_turn", "output": {"message": {"content": []}}},
            LLMOutputError,
        ),
        (
            {
                "stopReason": "end_turn",
                "output": {"message": {"content": [{"text": "  "}]}},
            },
            LLMOutputError,
        ),
    ],
)
def test_stop_reasons_and_empty_output_map_to_errors(
    reply: Any, error: type[Exception]
) -> None:
    llm, _ = _provider(reply)
    with pytest.raises(error):
        _complete(llm)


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
    llm, _ = _provider(exc)
    with pytest.raises(error):
        _complete(llm)


def test_read_timeout_maps_to_timeout() -> None:
    llm, _ = _provider(ReadTimeoutError(endpoint_url="http://localhost:4566"))
    with pytest.raises(LLMTimeoutError):
        _complete(llm)


def test_connection_failure_maps_to_unavailable() -> None:
    llm, _ = _provider(BotoCoreError(error_code="ConnectTimeout", error_message="down"))
    with pytest.raises(LLMUnavailableError):
        _complete(llm)
