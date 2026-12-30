from app.platform.llm.utils.sanitize import sanitize_post_html
from app.platform.llm.utils.text import clean_html, extract_json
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
