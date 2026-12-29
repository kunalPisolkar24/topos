from collections.abc import Iterator, Sequence

import pytest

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
