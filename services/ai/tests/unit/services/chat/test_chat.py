from collections.abc import Iterator, Sequence
from datetime import datetime
from typing import Any, cast

import pytest
from langchain_core.callbacks.base import BaseCallbackHandler
from langsmith.client import Client

from app.platform.llm.errors import (
    ContentFilteredError,
    LLMTimeoutError,
    LLMUnavailableError,
)
from app.platform.llm.interfaces import ToolReply, ToolRequest, ToolSpec, TurnMessage
from app.platform.llm.prompts import (
    EXPAND_QUERY_PROMPT,
    JUDGE_RELEVANCE_PROMPT,
    REWRITE_QUERY_PROMPT,
)
from app.platform.rerank.errors import RerankError
from app.platform.vector.inputs import ChunkHit, FeedCandidate, PostIndexInput
from app.services.chat.chat import ChatServiceImpl
from app.services.chat.constants import NOT_FOUND_TEXT
from app.services.chat.inputs import (
    ChatDependencies,
    ChatInput,
    HistoryTurn,
)
from app.services.chat.utils.tracing import chat_trace_config


class FakeLLM:
    def __init__(self) -> None:
        self.complete_calls: list[tuple[str, str]] = []
        self.stream_calls: list[tuple[str, str]] = []
        self.tool_calls: list[
            tuple[str, tuple[TurnMessage, ...], tuple[ToolSpec, ...]]
        ] = []
        self.complete_replies: dict[str, list[str | BaseException]] = {}
        self.stream_deltas: list[str | BaseException] = ["answer [1]"]
        self.tool_replies: list[ToolReply | BaseException] = []

    def complete(
        self, system: str, user: str, *, max_tokens: int, temperature: float
    ) -> str:
        self.complete_calls.append((system, user))
        queue = self.complete_replies.get(system)
        item: str | BaseException = queue.pop(0) if queue else ""
        if isinstance(item, BaseException):
            raise item
        return item

    def stream(
        self, system: str, user: str, *, max_tokens: int, temperature: float
    ) -> Iterator[str]:
        self.stream_calls.append((system, user))
        for item in self.stream_deltas:
            if isinstance(item, BaseException):
                raise item
            yield item

    def tool_turn(
        self,
        system: str,
        messages: Sequence[TurnMessage],
        tools: Sequence[ToolSpec],
        *,
        max_tokens: int,
        temperature: float,
    ) -> ToolReply:
        self.tool_calls.append((system, tuple(messages), tuple(tools)))
        item: ToolReply | BaseException = (
            self.tool_replies.pop(0) if self.tool_replies else ToolReply(text="enough")
        )
        if isinstance(item, BaseException):
            raise item
        return item


class FakePostIndex:
    def __init__(self) -> None:
        self.chunk_results: dict[str, list[ChunkHit]] = {}
        self.chunk_queue: list[list[ChunkHit]] = []
        self.search_calls: list[tuple[str, int]] = []
        self.chunks_by_post: dict[str, list[ChunkHit]] = {}
        self.related_results: dict[str, list[str]] = {}

    def ping(self) -> None:
        pass

    def ensure_collection(self) -> None:
        pass

    def index_post(self, post: PostIndexInput) -> None:
        raise AssertionError("chat must not index posts")

    def delete_post(self, post_id: str) -> None:
        raise AssertionError("chat must not delete posts")

    def search(self, query: str, *, offset: int, limit: int) -> list[str]:
        raise AssertionError("chat must search chunks, not post ids")

    def related(self, post_id: str) -> list[str]:
        return list(self.related_results.get(post_id, []))

    def feed_candidates(
        self,
        dense: Sequence[float],
        *,
        exclude_post_ids: Sequence[str],
        created_after: datetime,
        limit: int,
    ) -> list[FeedCandidate]:
        raise AssertionError("chat must not fetch feed candidates")

    def get_post_vector(self, post_id: str) -> None:
        raise AssertionError("chat must not fetch post vectors")

    def search_chunks(self, query: str, *, limit: int) -> list[ChunkHit]:
        self.search_calls.append((query, limit))
        if self.chunk_queue:
            return list(self.chunk_queue.pop(0))
        return list(self.chunk_results.get(query, []))

    def get_post_chunks(self, post_id: str) -> list[ChunkHit]:
        return list(self.chunks_by_post.get(post_id, []))

    def close(self) -> None:
        pass


class FakeReranker:
    def __init__(
        self, scores: list[float] | None = None, *, fail: bool = False
    ) -> None:
        self._scores = scores
        self._fail = fail
        self.calls: list[tuple[str, tuple[str, ...]]] = []

    def rerank(self, query: str, documents: Sequence[str]) -> list[float]:
        self.calls.append((query, tuple(documents)))
        if self._fail:
            raise RerankError("reranker down")
        if self._scores is not None:
            return list(self._scores)
        return [0.0] * len(documents)


def _hit(
    post_id: str, title: str, text: str, *, heading: str = "", index: int = 0
) -> ChunkHit:
    return ChunkHit(
        post_id=post_id,
        title=title,
        heading=heading,
        text=text,
        chunk_index=index,
    )


def _three_posts() -> list[ChunkHit]:
    return [
        _hit("post-1", "Rust Guide", "Rust is a systems language."),
        _hit("post-2", "Borrowing", "The borrow checker enforces ownership."),
        _hit("post-3", "Cargo", "Cargo builds Rust projects."),
    ]


def _service(
    llm: FakeLLM,
    index: FakePostIndex,
    reranker: FakeReranker | None = None,
    *,
    max_history_turns: int = 10,
    max_context_chars: int = 12000,
    deadline_seconds: float = 120.0,
    judge_enabled: bool = True,
    langsmith_client: Client | None = None,
) -> ChatServiceImpl:
    return ChatServiceImpl(
        ChatDependencies(
            llm=llm,
            post_index=index,
            reranker=reranker,
            top_k_default=5,
            max_history_turns=max_history_turns,
            max_history_chars=12000,
            max_context_chars=max_context_chars,
            judge_enabled=judge_enabled,
            deadline_seconds=deadline_seconds,
            langsmith_client=langsmith_client,
            langsmith_project="topos-ai" if langsmith_client is not None else None,
        )
    )


def _input(
    query: str = "What is rust?",
    history: list[HistoryTurn] | None = None,
) -> ChatInput:
    return ChatInput(query=query, history=history or [], thread_id="chat-1")


def test_direct_answer_streams_and_cites_without_rewrite_or_judge() -> None:
    llm = FakeLLM()
    index = FakePostIndex()
    index.chunk_results["What is rust?"] = _three_posts()
    llm.stream_deltas = ["Rust is ", "a language [1]."]
    service = _service(llm, index)

    result = service.answer(_input())

    assert result.content == "Rust is a language [1]."
    assert result.cited_post_ids == ["post-1"]
    assert llm.complete_calls == []
    assert llm.tool_calls == []


def test_stream_answer_yields_deltas_then_done_with_citations() -> None:
    llm = FakeLLM()
    index = FakePostIndex()
    index.chunk_results["What is rust?"] = _three_posts()
    llm.stream_deltas = ["Rust ", "is [2]."]
    service = _service(llm, index)

    events = list(service.stream_answer(_input()))

    assert [event.delta for event in events if event.delta] == ["Rust ", "is [2]."]
    assert events[-1].done
    assert events[-1].cited_post_ids == ["post-2"]
    assert all(event.error == "" for event in events)


def test_follow_up_is_rewritten_with_history() -> None:
    llm = FakeLLM()
    index = FakePostIndex()
    index.chunk_results["Topos pricing plans cost"] = _three_posts()
    llm.complete_replies[REWRITE_QUERY_PROMPT] = ["Topos pricing plans cost"]
    service = _service(llm, index)
    history = [
        HistoryTurn(role="user", content="tell me about topos"),
        HistoryTurn(role="assistant", content="it is a blog platform"),
    ]

    result = service.answer(_input("what about its pricing?", history))

    assert index.search_calls[0][0] == "Topos pricing plans cost"
    assert result.cited_post_ids == ["post-1"]


def test_rewrite_failure_falls_back_to_original_query() -> None:
    llm = FakeLLM()
    index = FakePostIndex()
    index.chunk_results["What is rust?"] = _three_posts()
    llm.complete_replies[REWRITE_QUERY_PROMPT] = [LLMUnavailableError("down")]
    service = _service(llm, index)
    history = [HistoryTurn(role="user", content="hi")]

    service.answer(_input(history=history))

    assert index.search_calls[0][0] == "What is rust?"


def test_empty_retrieval_expands_once_and_recovers() -> None:
    llm = FakeLLM()
    index = FakePostIndex()
    index.chunk_queue = [[], _three_posts()]
    llm.complete_replies[EXPAND_QUERY_PROMPT] = ["rust language"]
    service = _service(llm, index)

    result = service.answer(_input())

    assert [call[0] for call in index.search_calls] == [
        "What is rust?",
        "rust language",
    ]
    assert [call[0] for call in llm.complete_calls] == [EXPAND_QUERY_PROMPT]
    assert result.cited_post_ids == ["post-1"]


def test_empty_after_retry_answers_not_found_without_streaming() -> None:
    llm = FakeLLM()
    index = FakePostIndex()
    index.chunk_queue = [[], []]
    llm.complete_replies[EXPAND_QUERY_PROMPT] = ["rust language"]
    service = _service(llm, index)

    result = service.answer(_input())

    assert result.content == NOT_FOUND_TEXT
    assert result.cited_post_ids == []
    assert llm.stream_calls == []


def test_thin_retrieval_judge_relevant_skips_tools() -> None:
    llm = FakeLLM()
    index = FakePostIndex()
    index.chunk_results["What is rust?"] = [_hit("post-1", "Rust", "Rust text.")]
    llm.complete_replies[JUDGE_RELEVANCE_PROMPT] = [
        '{"relevant": true, "evidence_post_index": 1}'
    ]
    service = _service(llm, index)

    result = service.answer(_input())

    assert result.cited_post_ids == ["post-1"]
    assert [call[0] for call in llm.complete_calls] == [JUDGE_RELEVANCE_PROMPT]
    assert llm.tool_calls == []


def test_thin_retrieval_judge_irrelevant_recovers_via_tools() -> None:
    llm = FakeLLM()
    index = FakePostIndex()
    index.chunk_results["What is rust?"] = [_hit("post-1", "Rust", "Weak text.")]
    index.chunk_results["rust borrow checker"] = [
        _hit("post-9", "Borrowing", "The borrow checker enforces ownership.")
    ]
    llm.complete_replies[JUDGE_RELEVANCE_PROMPT] = [
        '{"relevant": false, "evidence_post_index": null}'
    ]
    llm.tool_replies = [
        ToolReply(
            text="",
            tool_requests=(
                ToolRequest(
                    id="t1",
                    name="search_posts",
                    arguments={"query": "rust borrow checker"},
                ),
            ),
        ),
        ToolReply(text="enough"),
    ]
    llm.stream_deltas = ["Ownership is enforced [2]."]
    service = _service(llm, index)

    result = service.answer(_input())

    assert result.cited_post_ids == ["post-9"]
    assert ("rust borrow checker", 9) in index.search_calls


def test_thin_judge_irrelevant_tool_excerpt_for_same_post_answers() -> None:
    llm = FakeLLM()
    index = FakePostIndex()
    index.chunk_results["What is rust?"] = [_hit("post-1", "Rust", "Weak text.")]
    index.chunk_results["rust deep"] = [
        _hit("post-1", "Rust", "Deep excerpt about ownership.")
    ]
    llm.complete_replies[JUDGE_RELEVANCE_PROMPT] = [
        '{"relevant": false, "evidence_post_index": null}'
    ]
    llm.tool_replies = [
        ToolReply(
            text="",
            tool_requests=(
                ToolRequest(
                    id="t1",
                    name="search_posts",
                    arguments={"query": "rust deep"},
                ),
            ),
        ),
        ToolReply(text="enough"),
    ]
    llm.stream_deltas = ["Ownership [1]."]
    service = _service(llm, index)

    result = service.answer(_input())

    assert result.content == "Ownership [1]."
    assert result.cited_post_ids == ["post-1"]
    assert len(llm.stream_calls) == 1


def test_thin_judge_irrelevant_and_tools_find_nothing_answers_not_found() -> None:
    llm = FakeLLM()
    index = FakePostIndex()
    index.chunk_results["What is rust?"] = [_hit("post-1", "Rust", "Weak text.")]
    llm.complete_replies[JUDGE_RELEVANCE_PROMPT] = [
        '{"relevant": false, "evidence_post_index": null}'
    ]
    llm.tool_replies = [
        ToolReply(
            text="",
            tool_requests=(
                ToolRequest(
                    id="t1",
                    name="search_posts",
                    arguments={"query": "unrelated topic"},
                ),
            ),
        ),
        ToolReply(text="enough"),
    ]
    service = _service(llm, index)

    result = service.answer(_input())

    assert result.content == NOT_FOUND_TEXT
    assert result.cited_post_ids == []
    assert llm.stream_calls == []


def test_judge_garbage_verdict_fails_open() -> None:
    llm = FakeLLM()
    index = FakePostIndex()
    index.chunk_results["What is rust?"] = [_hit("post-1", "Rust", "Rust text.")]
    llm.complete_replies[JUDGE_RELEVANCE_PROMPT] = ["not json at all"]
    service = _service(llm, index)

    result = service.answer(_input())

    assert result.cited_post_ids == ["post-1"]
    assert llm.tool_calls == []


def test_tool_loop_is_capped() -> None:
    llm = FakeLLM()
    index = FakePostIndex()
    index.chunk_results["What is rust?"] = [
        _hit("post-1", "Rust Guide", "Rust is a systems language.")
    ]
    index.chunk_results["rust"] = [_hit("post-9", "More", "More rust text.")]
    llm.complete_replies[JUDGE_RELEVANCE_PROMPT] = [
        '{"relevant": false, "evidence_post_index": null}'
    ]
    request = ToolRequest(id="t", name="search_posts", arguments={"query": "rust"})
    llm.tool_replies = [ToolReply(text="", tool_requests=(request,))] * 5
    service = _service(llm, index)

    result = service.answer(_input())

    assert len(llm.tool_calls) == 3
    assert result.cited_post_ids == ["post-1"]


def test_thin_retrieval_with_judge_disabled_skips_tools() -> None:
    llm = FakeLLM()
    index = FakePostIndex()
    index.chunk_results["What is rust?"] = [_hit("post-1", "Rust", "Rust text.")]
    service = _service(llm, index, judge_enabled=False)

    result = service.answer(_input())

    assert result.cited_post_ids == ["post-1"]
    assert llm.complete_calls == []
    assert llm.tool_calls == []


def test_unknown_tool_returns_error_result_and_continues() -> None:
    llm = FakeLLM()
    index = FakePostIndex()
    index.chunk_results["What is rust?"] = [_hit("post-1", "Rust", "Weak text.")]
    index.chunk_results["rust deep"] = [
        _hit("post-1", "Rust", "Deep excerpt about ownership.")
    ]
    llm.complete_replies[JUDGE_RELEVANCE_PROMPT] = [
        '{"relevant": false, "evidence_post_index": null}'
    ]
    llm.tool_replies = [
        ToolReply(
            text="",
            tool_requests=(ToolRequest(id="t1", name="nope", arguments={}),),
        ),
        ToolReply(
            text="",
            tool_requests=(
                ToolRequest(
                    id="t2",
                    name="search_posts",
                    arguments={"query": "rust deep"},
                ),
            ),
        ),
        ToolReply(text="enough"),
    ]
    llm.stream_deltas = ["Deep [1]."]
    service = _service(llm, index)

    result = service.answer(_input())

    assert result.content == "Deep [1]."
    assert result.cited_post_ids == ["post-1"]
    assert len(llm.tool_calls) == 3
    assert any("unknown tool" in message.text for message in llm.tool_calls[1][1])


def test_reranker_reorders_posts_and_citations_follow() -> None:
    llm = FakeLLM()
    index = FakePostIndex()
    index.chunk_results["What is rust?"] = [
        _hit("post-1", "Weak", "weak text"),
        _hit("post-2", "Strong", "strong text"),
        _hit("post-3", "Mid", "mid text"),
    ]
    reranker = FakeReranker([0.1, 0.9, 0.5])
    llm.stream_deltas = ["grounded [1]"]
    service = _service(llm, index, reranker)

    result = service.answer(_input())

    assert result.cited_post_ids == ["post-2"]
    assert llm.stream_calls[0][1].index("Strong") < llm.stream_calls[0][1].index("Weak")


def test_reranker_failure_falls_back_to_search_order() -> None:
    llm = FakeLLM()
    index = FakePostIndex()
    index.chunk_results["What is rust?"] = _three_posts()
    service = _service(llm, index, FakeReranker(fail=True))

    result = service.answer(_input())

    assert result.cited_post_ids == ["post-1"]


def test_citations_dedupe_and_ignore_out_of_range() -> None:
    llm = FakeLLM()
    index = FakePostIndex()
    index.chunk_results["What is rust?"] = _three_posts()
    llm.stream_deltas = ["see [2] and [2] again and [99] and [1]"]
    service = _service(llm, index)

    result = service.answer(_input())

    assert result.cited_post_ids == ["post-2", "post-1"]


def test_mid_stream_llm_error_becomes_error_event_without_partial_text() -> None:
    llm = FakeLLM()
    index = FakePostIndex()
    index.chunk_results["What is rust?"] = _three_posts()
    llm.stream_deltas = ["partial ", LLMUnavailableError("down")]
    service = _service(llm, index)

    events = list(service.stream_answer(_input()))

    assert all(event.delta == "" for event in events)
    assert events[0].error == "chat generation failed"
    assert isinstance(events[0].error_exc, LLMUnavailableError)
    assert events[-1].done


def test_filtered_stream_raises_the_filtered_error_for_direct_answers() -> None:
    llm = FakeLLM()
    index = FakePostIndex()
    index.chunk_results["What is rust?"] = _three_posts()
    llm.stream_deltas = ["partial ", ContentFilteredError("guardrail")]
    service = _service(llm, index)

    with pytest.raises(ContentFilteredError):
        service.answer(_input())


def test_expired_deadline_raises_timeout_for_direct_answers() -> None:
    llm = FakeLLM()
    index = FakePostIndex()
    index.chunk_results["What is rust?"] = _three_posts()
    service = _service(llm, index, deadline_seconds=0.0)

    with pytest.raises(LLMTimeoutError):
        service.answer(_input())


def test_mid_stream_llm_error_raises_for_direct_answer() -> None:
    llm = FakeLLM()
    index = FakePostIndex()
    index.chunk_results["What is rust?"] = _three_posts()
    llm.stream_deltas = ["partial ", LLMUnavailableError("down")]
    service = _service(llm, index)

    with pytest.raises(LLMUnavailableError):
        service.answer(_input())


def test_history_is_windowed_to_last_turns() -> None:
    llm = FakeLLM()
    index = FakePostIndex()
    index.chunk_results["rewritten rust"] = _three_posts()
    llm.complete_replies[REWRITE_QUERY_PROMPT] = ["rewritten rust"]
    service = _service(llm, index, max_history_turns=3)
    history = [
        HistoryTurn(
            role="user" if i % 2 == 0 else "assistant", content=f"turn-{i}-marker"
        )
        for i in range(6)
    ]

    service.answer(_input("follow up?", history))

    rewrite_user = llm.complete_calls[0][1]
    assert "turn-0-marker" not in rewrite_user
    assert "turn-5-marker" in rewrite_user


def test_summary_entry_is_preserved_in_prompts() -> None:
    llm = FakeLLM()
    index = FakePostIndex()
    index.chunk_results["What is rust?"] = _three_posts()
    service = _service(llm, index, max_history_turns=2)
    history = [
        HistoryTurn(role="summary", content="earlier summary marker"),
        HistoryTurn(role="user", content="first"),
        HistoryTurn(role="assistant", content="second"),
        HistoryTurn(role="user", content="third"),
    ]

    service.answer(_input(history=history))

    answer_user = llm.stream_calls[0][1]
    assert "earlier summary marker" in answer_user
    assert "third" in answer_user


def test_invalid_history_role_is_rejected() -> None:
    service = _service(FakeLLM(), FakePostIndex())
    with pytest.raises(ValueError, match="unsupported history role"):
        service.stream_answer(_input(history=[HistoryTurn(role="system", content="x")]))


def test_summary_not_first_is_rejected() -> None:
    service = _service(FakeLLM(), FakePostIndex())
    history = [
        HistoryTurn(role="user", content="hi"),
        HistoryTurn(role="summary", content="late"),
    ]
    with pytest.raises(ValueError, match="summary turn"):
        service.stream_answer(_input(history=history))


def test_blank_query_is_rejected() -> None:
    service = _service(FakeLLM(), FakePostIndex())
    with pytest.raises(ValueError, match="query"):
        service.stream_answer(_input("   "))


def test_expired_deadline_fails_before_any_llm_call() -> None:
    llm = FakeLLM()
    index = FakePostIndex()
    index.chunk_results["What is rust?"] = _three_posts()
    service = _service(llm, index, deadline_seconds=0.0)

    events = list(service.stream_answer(_input()))

    assert any(event.error for event in events)
    assert events[-1].done
    assert llm.complete_calls == []
    assert llm.tool_calls == []
    assert llm.stream_calls == []


def test_context_budget_skips_oversized_posts_but_keeps_smaller_ones() -> None:
    llm = FakeLLM()
    index = FakePostIndex()
    index.chunk_results["What is rust?"] = [
        _hit("post-1", "FirstTitle", "x" * 40),
        _hit("post-2", "HugeTitle", "y" * 500),
        _hit("post-3", "ThirdTitle", "z" * 10),
    ]
    service = _service(llm, index, max_context_chars=120)

    service.answer(_input())

    answer_user = llm.stream_calls[0][1]
    assert "FirstTitle" in answer_user
    assert "HugeTitle" not in answer_user
    assert "ThirdTitle" in answer_user


def test_context_budget_truncates_posts() -> None:
    llm = FakeLLM()
    index = FakePostIndex()
    index.chunk_results["What is rust?"] = [
        _hit("post-1", "FirstTitle", "x" * 100),
        _hit("post-2", "SecondTitle", "y" * 100),
        _hit("post-3", "ThirdTitle", "z" * 100),
    ]
    service = _service(llm, index, max_context_chars=80)

    service.answer(_input())

    answer_user = llm.stream_calls[0][1]
    assert "FirstTitle" in answer_user
    assert "SecondTitle" not in answer_user
    assert "ThirdTitle" not in answer_user


def test_a_langsmith_client_traces_the_chat_graph(
    monkeypatch: pytest.MonkeyPatch,
) -> None:
    llm = FakeLLM()
    index = FakePostIndex()
    index.chunk_results["What is rust?"] = _three_posts()
    client = cast(Client, object())
    captured: dict[str, Any] = {}

    class _NoopTracer(BaseCallbackHandler):
        pass

    def fake_tracer(**kwargs: Any) -> _NoopTracer:
        captured.update(kwargs)
        return _NoopTracer()

    monkeypatch.setattr("app.services.chat.utils.tracing.LangChainTracer", fake_tracer)
    service = _service(llm, index, langsmith_client=client)

    class _GraphSpy:
        def __init__(self, inner: Any) -> None:
            self._inner = inner
            self.config: Any = None

        def stream(self, state: Any, **kwargs: Any) -> Iterator[Any]:
            self.config = kwargs.get("config")
            return self._inner.stream(state, **kwargs)

    spy = _GraphSpy(service._graph)
    service._graph = cast(Any, spy)

    result = service.answer(_input())

    assert result.content == "answer [1]"
    assert captured["client"] is client
    assert captured["project_name"] == "topos-ai"
    assert spy.config["run_name"] == "chat"
    assert spy.config["tags"] == ["chat"]
    assert spy.config["metadata"] == {"thread_id": "chat-1", "session_id": "chat-1"}
    assert isinstance(spy.config["callbacks"][0], _NoopTracer)


def test_chat_trace_config_stays_empty_without_a_client() -> None:
    assert chat_trace_config(None, "topos-ai", "chat-1") == {}


def test_chat_trace_config_names_the_run_and_thread() -> None:
    client = cast(Client, object())

    config = cast(Any, chat_trace_config(client, "topos-ai", "chat-1"))

    assert config["run_name"] == "chat"
    assert config["tags"] == ["chat"]
    assert config["metadata"] == {"thread_id": "chat-1", "session_id": "chat-1"}
    tracer = config["callbacks"][0]  # type: ignore[index]
    assert tracer.client is client
    assert tracer.project_name == "topos-ai"


def test_chat_trace_config_omits_session_for_a_blank_thread() -> None:
    client = cast(Client, object())

    config = cast(Any, chat_trace_config(client, "topos-ai", ""))

    assert config["metadata"] == {"thread_id": ""}
