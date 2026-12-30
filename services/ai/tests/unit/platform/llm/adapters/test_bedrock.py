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
from app.platform.llm.interfaces import (
    Completion,
    StreamEvent,
    ToolReply,
    ToolRequest,
    ToolSpec,
    TurnMessage,
)

_MODEL = "global.anthropic.claude-haiku-5-5"


class StubEventStream:
    def __init__(self, events: Any) -> None:
        self._events = events
        self.closed = False

    def __iter__(self) -> Any:
        return iter(self._events)

    def close(self) -> None:
        self.closed = True


class StubConverse:
    def __init__(self, reply: Any, stream_reply: Any = None) -> None:
        self._reply = reply
        self._stream_reply = stream_reply
        self.calls: list[dict[str, Any]] = []
        self.stream_calls: list[dict[str, Any]] = []
        self.last_stream: StubEventStream | None = None

    def converse(self, **kwargs: Any) -> Any:
        self.calls.append(kwargs)
        if isinstance(self._reply, BaseException):
            raise self._reply
        return self._reply

    def converse_stream(self, **kwargs: Any) -> Any:
        self.stream_calls.append(kwargs)
        if isinstance(self._stream_reply, BaseException):
            raise self._stream_reply
        self.last_stream = StubEventStream(self._stream_reply)
        return {"stream": self.last_stream}


def _adapter(
    reply: Any, stream_reply: Any = None
) -> tuple[BedrockAdapter, StubConverse]:
    client = StubConverse(reply, stream_reply=stream_reply)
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


def _delta(text: str) -> dict[str, Any]:
    return {"contentBlockDelta": {"delta": {"text": text}, "contentBlockIndex": 0}}


def _stream(adapter: BedrockAdapter) -> list[StreamEvent]:
    return list(adapter.stream("sys", "user", max_tokens=128, temperature=0.2))


def test_stream_yields_deltas_then_finished_event() -> None:
    adapter, client = _adapter(
        None,
        stream_reply=[
            _delta("hello "),
            _delta("world"),
            {"messageStop": {"stopReason": "end_turn"}},
            {"metadata": {"usage": {"inputTokens": 10, "outputTokens": 3}}},
        ],
    )

    assert _stream(adapter) == [
        StreamEvent(delta="hello "),
        StreamEvent(delta="world"),
        StreamEvent(
            stop_reason="end_turn", input_tokens=10, output_tokens=3, finished=True
        ),
    ]
    assert client.stream_calls == [
        {
            "modelId": _MODEL,
            "system": [{"text": "sys"}],
            "messages": [{"role": "user", "content": [{"text": "user"}]}],
            "inferenceConfig": {"maxTokens": 128, "temperature": 0.2},
        }
    ]
    assert client.last_stream is not None and client.last_stream.closed


def test_stream_client_error_on_call_maps_to_unavailable() -> None:
    exc = ClientError(
        {"Error": {"Code": "ThrottlingException", "Message": "busy"}}, "ConverseStream"
    )
    adapter, _ = _adapter(None, stream_reply=exc)
    with pytest.raises(LLMUnavailableError):
        _stream(adapter)


def test_stream_error_mid_iteration_keeps_prior_deltas() -> None:
    def events() -> Any:
        yield _delta("hello ")
        raise ClientError(
            {"Error": {"Code": "ThrottlingException", "Message": "busy"}},
            "ConverseStream",
        )

    adapter, _ = _adapter(None, stream_reply=events())
    collected: list[StreamEvent] = []
    stream = iter(adapter.stream("sys", "user", max_tokens=128, temperature=0.2))
    with pytest.raises(LLMUnavailableError):
        while True:
            try:
                collected.append(next(stream))
            except StopIteration:
                break
    assert collected == [StreamEvent(delta="hello ")]


@pytest.mark.parametrize(
    ("stop_reason", "error"),
    [("max_tokens", LLMOutputError), ("content_filtered", ContentFilteredError)],
)
def test_stream_bad_stop_reason_raises_after_deltas(
    stop_reason: str, error: type[Exception]
) -> None:
    adapter, _ = _adapter(
        None,
        stream_reply=[_delta("partial"), {"messageStop": {"stopReason": stop_reason}}],
    )
    collected: list[StreamEvent] = []
    stream = iter(adapter.stream("sys", "user", max_tokens=128, temperature=0.2))
    with pytest.raises(error):
        while True:
            try:
                collected.append(next(stream))
            except StopIteration:
                break
    assert collected == [StreamEvent(delta="partial")]


def _tool_messages() -> list[TurnMessage]:
    return [
        TurnMessage(role="user", text="what is topos?"),
        TurnMessage(
            role="assistant",
            tool_calls=(
                ToolRequest(id="t1", name="search_posts", arguments={"query": "topos"}),
            ),
        ),
        TurnMessage(role="tool", text="found posts", tool_result_id="t1"),
    ]


def _tools() -> list[ToolSpec]:
    return [
        ToolSpec(
            name="search_posts",
            description="Search posts",
            input_schema={
                "type": "object",
                "properties": {"query": {"type": "string"}},
                "required": ["query"],
            },
        )
    ]


def test_tool_turn_request_shape_and_reply_parse() -> None:
    adapter, client = _adapter(
        {
            "stopReason": "tool_use",
            "output": {
                "message": {
                    "role": "assistant",
                    "content": [
                        {"text": "checking "},
                        {
                            "toolUse": {
                                "toolUseId": "t2",
                                "name": "search_posts",
                                "input": {"query": "topos blog", "limit": 2},
                            }
                        },
                        {"toolUse": {"toolUseId": "t3", "name": "related_posts"}},
                    ],
                }
            },
            "usage": {"inputTokens": 12, "outputTokens": 4},
        }
    )

    reply = adapter.tool_turn(
        "sys", _tool_messages(), _tools(), max_tokens=128, temperature=0.2
    )

    assert reply == ToolReply(
        text="checking ",
        tool_requests=(
            ToolRequest(
                id="t2",
                name="search_posts",
                arguments={"query": "topos blog", "limit": 2},
            ),
            ToolRequest(id="t3", name="related_posts", arguments={}),
        ),
        stop_reason="tool_use",
        input_tokens=12,
        output_tokens=4,
    )
    assert client.calls == [
        {
            "modelId": _MODEL,
            "system": [{"text": "sys"}],
            "messages": [
                {"role": "user", "content": [{"text": "what is topos?"}]},
                {
                    "role": "assistant",
                    "content": [
                        {
                            "toolUse": {
                                "toolUseId": "t1",
                                "name": "search_posts",
                                "input": {"query": "topos"},
                            }
                        }
                    ],
                },
                {
                    "role": "user",
                    "content": [
                        {
                            "toolResult": {
                                "toolUseId": "t1",
                                "content": [{"text": "found posts"}],
                            }
                        }
                    ],
                },
            ],
            "toolConfig": {
                "tools": [
                    {
                        "toolSpec": {
                            "name": "search_posts",
                            "description": "Search posts",
                            "inputSchema": {
                                "json": {
                                    "type": "object",
                                    "properties": {"query": {"type": "string"}},
                                    "required": ["query"],
                                }
                            },
                        },
                    }
                ]
            },
            "inferenceConfig": {"maxTokens": 128, "temperature": 0.2},
        }
    ]


def test_tool_turn_malformed_tool_input_maps_to_output_error() -> None:
    adapter, _ = _adapter(
        {
            "stopReason": "tool_use",
            "output": {
                "message": {
                    "content": [
                        {
                            "toolUse": {
                                "toolUseId": "t2",
                                "name": "search_posts",
                                "input": ["not-an-object"],
                            }
                        }
                    ]
                }
            },
        }
    )
    with pytest.raises(LLMOutputError):
        adapter.tool_turn(
            "sys", _tool_messages(), _tools(), max_tokens=128, temperature=0.2
        )


@pytest.mark.parametrize(
    ("stop_reason", "error"),
    [("max_tokens", LLMOutputError), ("content_filtered", ContentFilteredError)],
)
def test_tool_turn_bad_stop_reason_maps_to_error(
    stop_reason: str, error: type[Exception]
) -> None:
    adapter, _ = _adapter(
        {
            "stopReason": stop_reason,
            "output": {"message": {"content": []}},
        }
    )
    with pytest.raises(error):
        adapter.tool_turn(
            "sys", _tool_messages(), _tools(), max_tokens=128, temperature=0.2
        )


def test_tool_turn_unknown_role_is_value_error() -> None:
    adapter, client = _adapter(None)
    with pytest.raises(ValueError, match="unsupported turn role"):
        adapter.tool_turn(
            "sys",
            [TurnMessage(role="system", text="x")],
            _tools(),
            max_tokens=128,
            temperature=0.2,
        )
    assert client.calls == []


def test_tool_turn_tool_message_without_result_id_is_value_error() -> None:
    adapter, client = _adapter(None)
    with pytest.raises(ValueError, match="tool_result_id"):
        adapter.tool_turn(
            "sys",
            [TurnMessage(role="tool", text="result")],
            _tools(),
            max_tokens=128,
            temperature=0.2,
        )
    assert client.calls == []
