from collections.abc import Iterator
from contextlib import contextmanager
from typing import Any, cast

import pytest
from langsmith.client import Client

import app.platform.llm.utils.tracing as llm_tracing
from app.platform.llm.utils.sanitize import sanitize_post_html
from app.platform.llm.utils.text import clean_html, extract_json
from app.platform.llm.utils.tracing import (
    finish_llm_run,
    llm_metadata,
    llm_run,
    usage_metadata,
)
from app.platform.llm.verify import repair_user_prompt, spec_for_length, verify_post


def test_clean_html_strips_markup_and_hidden_blocks() -> None:
    html = "<p>Hello <strong>rust</strong></p><script>evil()</script><style>.x{}</style>  world"
    assert clean_html(html) == "Hello rust world"


def test_clean_html_flushes_trailing_partial_text() -> None:
    assert clean_html("salt &am") == "salt &am"
    assert clean_html("a <") == "a <"


def test_clean_html_blank_input() -> None:
    assert clean_html("  ") == ""
    assert clean_html("<script>only script</script>") == ""


def test_extract_json_strips_fences() -> None:
    assert extract_json('```json\n{"a": 1}\n```') == '{"a": 1}'
    assert extract_json('{"a": 1}') == '{"a": 1}'


def test_verify_post_sections_and_forbidden_markup() -> None:
    quick = spec_for_length("QUICK")
    assert verify_post("<h2>one</h2><h2>two</h2>", quick) == []
    assert verify_post("<h2>one</h2>", quick) == ["sections=1 want 2-2"]
    assert "markdown-fence-in-body" in verify_post("<h2>a</h2><h2>b</h2>```x", quick)
    assert "forbidden-structural-tag" in verify_post(
        "<h1>t</h1><h2>a</h2><h2>b</h2>", quick
    )


def test_spec_defaults_to_standard() -> None:
    spec = spec_for_length("")
    assert (spec.want_min, spec.want_max) == (3, 4)
    assert (
        spec_for_length("DEEP_DIVE").want_min,
        spec_for_length("DEEP_DIVE").want_max,
    ) == (5, 6)


def test_repair_prompt_names_the_shape() -> None:
    prompt = repair_user_prompt(
        "orig", spec_for_length("QUICK"), ["sections=1 want 2-2"]
    )
    assert prompt.startswith("orig")
    assert "exactly 2 <h2> sections" in prompt
    assert "sections=1 want 2-2" in prompt


def test_sanitize_keeps_allowed_markup_and_drops_active_content() -> None:
    body = (
        '<h2>Title</h2><p onclick="evil()">Text '
        '<a href="javascript:alert(1)">link</a> '
        '<a href="https://example.com">ok</a></p>'
        "<script>alert(1)</script>"
    )
    cleaned = sanitize_post_html(body)
    assert "<h2>Title</h2>" in cleaned
    assert "onclick" not in cleaned
    assert "javascript:" not in cleaned
    assert "https://example.com" in cleaned
    assert "<script" not in cleaned
    assert sanitize_post_html("  ") == ""


def test_usage_metadata_totalizes_only_present_tokens() -> None:
    assert usage_metadata(10, 3) == {
        "input_tokens": 10,
        "output_tokens": 3,
        "total_tokens": 13,
    }
    assert usage_metadata(10, None) == {"input_tokens": 10}
    assert usage_metadata(None, 3) == {"output_tokens": 3}
    assert usage_metadata(None, None) == {}


def test_llm_metadata_carries_provider_model_and_sampling() -> None:
    assert llm_metadata("bedrock", "model-x", max_tokens=128, temperature=0.2) == {
        "provider": "bedrock",
        "model_id": "model-x",
        "max_tokens": 128,
        "temperature": 0.2,
    }


class _FakeRun:
    def __init__(self) -> None:
        self.set_calls: list[dict[str, Any]] = []

    def set(self, **kwargs: Any) -> None:
        self.set_calls.append(kwargs)


def test_finish_llm_run_sets_outputs_and_usage() -> None:
    run = _FakeRun()

    finish_llm_run(cast(Any, run), {"text": "hi"}, 10, 3)

    assert run.set_calls == [
        {
            "outputs": {"text": "hi"},
            "usage_metadata": {
                "input_tokens": 10,
                "output_tokens": 3,
                "total_tokens": 13,
            },
        }
    ]


def test_finish_llm_run_without_usage_sets_outputs_only() -> None:
    run = _FakeRun()

    finish_llm_run(cast(Any, run), {"text": "hi"}, None, None)

    assert run.set_calls == [{"outputs": {"text": "hi"}}]


def test_finish_llm_run_ignores_a_missing_run() -> None:
    finish_llm_run(None, {"text": "hi"}, 10, 3)


def test_llm_run_without_a_client_yields_none_without_tracing(
    monkeypatch: pytest.MonkeyPatch,
) -> None:
    def explode(*_args: Any, **_kwargs: Any) -> None:
        raise AssertionError("tracing must not start without a client")

    monkeypatch.setattr(llm_tracing, "trace", explode)
    monkeypatch.setattr(llm_tracing, "tracing_context", explode)

    with llm_run(None, "topos-ai", "n", {}, {}) as run:
        assert run is None


def test_llm_run_enables_tracing_for_the_injected_client(
    monkeypatch: pytest.MonkeyPatch,
) -> None:
    seen: dict[str, Any] = {}
    sentinel_run = object()

    @contextmanager
    def fake_tracing_context(**kwargs: Any) -> Iterator[None]:
        seen["context"] = kwargs
        yield

    @contextmanager
    def fake_trace(name: str, **kwargs: Any) -> Iterator[object]:
        seen["name"] = name
        seen["trace"] = kwargs
        yield sentinel_run

    monkeypatch.setattr(llm_tracing, "tracing_context", fake_tracing_context)
    monkeypatch.setattr(llm_tracing, "trace", fake_trace)
    monkeypatch.setattr(
        llm_tracing, "get_tracing_context", lambda: {"parent": "parent-1"}
    )
    client = cast(Client, object())

    with llm_run(client, "topos-ai", "n", {"a": 1}, {"m": 2}) as run:
        assert run is sentinel_run

    assert seen["context"]["enabled"] is True
    assert seen["context"]["client"] is client
    assert seen["context"]["project_name"] == "topos-ai"
    assert seen["context"]["parent"] == "parent-1"
    assert seen["name"] == "n"
    assert seen["trace"]["run_type"] == "llm"
    assert seen["trace"]["client"] is client
