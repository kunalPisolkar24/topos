from collections.abc import Iterator, Sequence
from contextlib import contextmanager
from typing import Any, cast

import pytest
from langsmith.client import Client

import app.platform.llm.strategies.bedrock as bedrock_strategy
from app.platform.llm.errors import LLMOutputError
from app.platform.llm.interfaces import (
    Completion,
    StreamEvent,
    ToolReply,
    ToolRequest,
    ToolSpec,
    TurnMessage,
)
from app.platform.llm.strategies.bedrock import BedrockStrategy

_MODEL = "global.anthropic.claude-haiku-5-5"


class StubAdapter:
    def __init__(
        self,
        completion: Completion,
        stream_events: Sequence[StreamEvent] = (),
        tool_reply: ToolReply | None = None,
    ) -> None:
        self._completion = completion
        self._stream_events = list(stream_events)
        self._tool_reply = tool_reply if tool_reply is not None else ToolReply(text="")
        self.calls: list[tuple[str, str, int, float]] = []
        self.stream_calls: list[tuple[str, str, int, float]] = []
        self.tool_calls: list[
            tuple[str, tuple[TurnMessage, ...], tuple[ToolSpec, ...], int, float]
        ] = []

    def complete(
        self, system: str, user: str, *, max_tokens: int, temperature: float
    ) -> Completion:
        self.calls.append((system, user, max_tokens, temperature))
        return self._completion

    def stream(
        self, system: str, user: str, *, max_tokens: int, temperature: float
    ) -> Iterator[StreamEvent]:
        self.stream_calls.append((system, user, max_tokens, temperature))
        yield from self._stream_events

    def tool_turn(
        self,
        system: str,
        messages: Sequence[TurnMessage],
        tools: Sequence[ToolSpec],
        *,
        max_tokens: int,
        temperature: float,
    ) -> ToolReply:
        self.tool_calls.append(
            (system, tuple(messages), tuple(tools), max_tokens, temperature)
        )
        return self._tool_reply


def _strategy(
    text: str,
    stream_events: Sequence[StreamEvent] = (),
    tool_reply: ToolReply | None = None,
) -> tuple[BedrockStrategy, StubAdapter]:
    adapter = StubAdapter(
        Completion(text=text, stop_reason="end_turn", input_tokens=10, output_tokens=3),
        stream_events=stream_events,
        tool_reply=tool_reply,
    )
    return BedrockStrategy(adapter, model_id=_MODEL), adapter


def test_complete_delegates_to_adapter_and_returns_text() -> None:
    strategy, adapter = _strategy("hello world")

    text = strategy.complete("sys", "user", max_tokens=128, temperature=0.2)

    assert text == "hello world"
    assert adapter.calls == [("sys", "user", 128, 0.2)]


@pytest.mark.parametrize("text", ["", "  "])
def test_empty_output_maps_to_output_error(text: str) -> None:
    strategy, _ = _strategy(text)
    with pytest.raises(LLMOutputError):
        strategy.complete("sys", "user", max_tokens=128, temperature=0.2)


def test_stream_yields_only_deltas() -> None:
    strategy, adapter = _strategy(
        "unused",
        stream_events=[
            StreamEvent(delta="hello "),
            StreamEvent(delta="world"),
            StreamEvent(
                stop_reason="end_turn", input_tokens=10, output_tokens=3, finished=True
            ),
        ],
    )

    deltas = list(strategy.stream("sys", "user", max_tokens=128, temperature=0.2))

    assert deltas == ["hello ", "world"]
    assert adapter.stream_calls == [("sys", "user", 128, 0.2)]


def test_empty_stream_maps_to_output_error() -> None:
    strategy, _ = _strategy(
        "unused",
        stream_events=[StreamEvent(stop_reason="end_turn", finished=True)],
    )
    with pytest.raises(LLMOutputError):
        list(strategy.stream("sys", "user", max_tokens=128, temperature=0.2))


def test_tool_turn_delegates_and_allows_tool_only_reply() -> None:
    reply = ToolReply(
        text="",
        tool_requests=(
            ToolRequest(id="t1", name="search_posts", arguments={"query": "x"}),
        ),
        stop_reason="tool_use",
    )
    strategy, adapter = _strategy("unused", tool_reply=reply)
    messages = [TurnMessage(role="user", text="q")]
    tools = [ToolSpec(name="search_posts", description="d", input_schema={})]

    result = strategy.tool_turn("sys", messages, tools, max_tokens=128, temperature=0.2)

    assert result == reply
    assert adapter.tool_calls == [
        ("sys", (TurnMessage(role="user", text="q"),), tuple(tools), 128, 0.2)
    ]


def test_tool_turn_empty_reply_maps_to_output_error() -> None:
    strategy, _ = _strategy("unused", tool_reply=ToolReply(text="  "))
    with pytest.raises(LLMOutputError):
        strategy.tool_turn(
            "sys",
            [TurnMessage(role="user", text="q")],
            [],
            max_tokens=128,
            temperature=0.2,
        )


class _FakeRun:
    def __init__(self) -> None:
        self.set_calls: list[dict[str, Any]] = []

    def set(self, **kwargs: Any) -> None:
        self.set_calls.append(kwargs)


def _patch_run(
    monkeypatch: pytest.MonkeyPatch, run: _FakeRun, captured: dict[str, Any]
) -> None:
    @contextmanager
    def fake_llm_run(
        client: Any,
        project: Any,
        name: str,
        inputs: dict[str, Any],
        metadata: dict[str, Any],
    ) -> Iterator[_FakeRun]:
        captured.update(
            client=client, project=project, name=name, inputs=inputs, metadata=metadata
        )
        yield run

    monkeypatch.setattr(bedrock_strategy, "llm_run", fake_llm_run)


def _traced(
    adapter: StubAdapter,
) -> BedrockStrategy:
    return BedrockStrategy(
        adapter,
        model_id=_MODEL,
        langsmith_client=cast(Client, object()),
        langsmith_project="topos-ai",
    )


def test_complete_records_an_llm_run_with_usage(
    monkeypatch: pytest.MonkeyPatch,
) -> None:
    _, adapter = _strategy("hello world")
    run = _FakeRun()
    captured: dict[str, Any] = {}
    _patch_run(monkeypatch, run, captured)

    text = _traced(adapter).complete("sys", "user", max_tokens=128, temperature=0.2)

    assert text == "hello world"
    assert captured["name"] == "bedrock.complete"
    assert captured["project"] == "topos-ai"
    assert captured["inputs"] == {"system": "sys", "user": "user"}
    assert captured["metadata"]["model_id"] == _MODEL
    assert run.set_calls == [
        {
            "outputs": {"text": "hello world", "stop_reason": "end_turn"},
            "usage_metadata": {
                "input_tokens": 10,
                "output_tokens": 3,
                "total_tokens": 13,
            },
        }
    ]


def test_complete_without_token_usage_records_outputs_only(
    monkeypatch: pytest.MonkeyPatch,
) -> None:
    adapter = StubAdapter(
        Completion(
            text="hello", stop_reason="end_turn", input_tokens=None, output_tokens=None
        )
    )
    run = _FakeRun()
    _patch_run(monkeypatch, run, {})

    _traced(adapter).complete("sys", "user", max_tokens=128, temperature=0.2)

    assert run.set_calls == [{"outputs": {"text": "hello", "stop_reason": "end_turn"}}]


def test_an_unusable_completion_never_ends_the_run(
    monkeypatch: pytest.MonkeyPatch,
) -> None:
    _, adapter = _strategy("  ")
    run = _FakeRun()
    _patch_run(monkeypatch, run, {})

    with pytest.raises(LLMOutputError):
        _traced(adapter).complete("sys", "user", max_tokens=128, temperature=0.2)

    assert run.set_calls == []


def test_stream_records_the_joined_text_and_usage(
    monkeypatch: pytest.MonkeyPatch,
) -> None:
    _, adapter = _strategy(
        "unused",
        stream_events=[
            StreamEvent(delta="hello "),
            StreamEvent(delta="world"),
            StreamEvent(
                stop_reason="end_turn", input_tokens=10, output_tokens=3, finished=True
            ),
        ],
    )
    run = _FakeRun()
    captured: dict[str, Any] = {}
    _patch_run(monkeypatch, run, captured)

    deltas = list(
        _traced(adapter).stream("sys", "user", max_tokens=128, temperature=0.2)
    )

    assert deltas == ["hello ", "world"]
    assert captured["name"] == "bedrock.stream"
    assert run.set_calls == [
        {
            "outputs": {"text": "hello world", "stop_reason": "end_turn"},
            "usage_metadata": {
                "input_tokens": 10,
                "output_tokens": 3,
                "total_tokens": 13,
            },
        }
    ]


def test_tool_turn_records_requests_and_usage(monkeypatch: pytest.MonkeyPatch) -> None:
    reply = ToolReply(
        text="",
        tool_requests=(
            ToolRequest(id="t1", name="search_posts", arguments={"query": "x"}),
        ),
        stop_reason="tool_use",
        input_tokens=10,
        output_tokens=3,
    )
    _, adapter = _strategy("unused", tool_reply=reply)
    run = _FakeRun()
    captured: dict[str, Any] = {}
    _patch_run(monkeypatch, run, captured)
    tools = [ToolSpec(name="search_posts", description="d", input_schema={})]

    _traced(adapter).tool_turn(
        "sys",
        [TurnMessage(role="user", text="q")],
        tools,
        max_tokens=128,
        temperature=0.2,
    )

    assert captured["name"] == "bedrock.tool_turn"
    assert captured["inputs"]["tools"] == [
        {"name": "search_posts", "description": "d", "input_schema": {}}
    ]
    assert run.set_calls == [
        {
            "outputs": {
                "text": "",
                "stop_reason": "tool_use",
                "tool_requests": [
                    {"id": "t1", "name": "search_posts", "arguments": {"query": "x"}}
                ],
            },
            "usage_metadata": {
                "input_tokens": 10,
                "output_tokens": 3,
                "total_tokens": 13,
            },
        }
    ]
