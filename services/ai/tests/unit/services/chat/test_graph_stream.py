from collections.abc import Iterator
from typing import Any, TypedDict

from langgraph.config import get_stream_writer
from langgraph.graph import END, START, StateGraph


class _SpikeState(TypedDict):
    deltas: list[str]


def _answer_node(state: _SpikeState) -> _SpikeState:
    writer = get_stream_writer()
    writer("hello ")
    writer("world")
    writer({"cited_post_ids": ["post-1"]})
    return {"deltas": [*state["deltas"], "hello ", "world"]}


def _build_graph():
    builder = StateGraph(_SpikeState)
    builder.add_node("answer", _answer_node)
    builder.add_edge(START, "answer")
    builder.add_edge("answer", END)
    return builder.compile()


def _frames() -> Iterator[Any]:
    graph = _build_graph()
    yield from graph.stream({"deltas": []}, stream_mode="custom")


def test_sync_graph_custom_stream_emits_in_order() -> None:
    payloads = list(_frames())
    assert payloads == ["hello ", "world", {"cited_post_ids": ["post-1"]}]


def test_sync_graph_custom_stream_runs_from_plain_callable() -> None:
    def collect() -> list[Any]:
        return list(_frames())

    assert collect() == ["hello ", "world", {"cited_post_ids": ["post-1"]}]
