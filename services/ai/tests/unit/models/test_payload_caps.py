import pytest
from pydantic import ValidationError

from app.handlers.chat.dto import ChatMessage, ChatRequest
from app.handlers.posts.dto import IndexPostRequest, SearchRequest


def test_index_post_rejects_oversized_fields() -> None:
    with pytest.raises(ValidationError):
        IndexPostRequest(title="t" * 501, body="body")
    with pytest.raises(ValidationError):
        IndexPostRequest(title="title", body="b" * 100_001)
    with pytest.raises(ValidationError):
        IndexPostRequest(title="title", body="body", summary="s" * 2001)
    with pytest.raises(ValidationError):
        IndexPostRequest(title="title", body="body", tags=["t"] * 51)
    with pytest.raises(ValidationError):
        IndexPostRequest(title="title", body="body", tags=["t" * 101])


def test_index_post_accepts_fields_at_the_cap() -> None:
    request = IndexPostRequest(
        title="t" * 500,
        body="b" * 100_000,
        summary="s" * 2000,
        tags=["t" * 100] * 50,
    )

    assert len(request.body) == 100_000
    assert len(request.tags) == 50


def test_search_rejects_oversized_query() -> None:
    with pytest.raises(ValidationError):
        SearchRequest(query="q" * 2001)


def test_chat_rejects_oversized_query_history_and_turns() -> None:
    with pytest.raises(ValidationError):
        ChatRequest(query="q" * 4001)
    with pytest.raises(ValidationError):
        ChatRequest(query="q", history=[ChatMessage(role="user", content="x")] * 51)
    with pytest.raises(ValidationError):
        ChatRequest(
            query="q",
            history=[ChatMessage(role="user", content="x" * 12001)],
        )
    with pytest.raises(ValidationError):
        ChatRequest(query="q", thread_id="t" * 201)


def test_chat_accepts_history_at_the_caps() -> None:
    request = ChatRequest(
        query="q" * 4000,
        history=[ChatMessage(role="summary", content="x" * 12000)],
        thread_id="t" * 200,
    )

    assert len(request.history) == 1
    assert request.history[0].content == "x" * 12000
