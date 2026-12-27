import json

from pydantic import ValidationError

from ...models.generation.generation import PostGenerationResponse
from ...platform.llm.errors import LLMOutputError
from ...platform.llm.utils.sanitize import sanitize_post_html
from ...platform.llm.utils.text import extract_json
from .constants import MAX_TAGS


def normalize_tags(value: object) -> list[str]:
    if not isinstance(value, list):
        return []
    seen: set[str] = set()
    tags: list[str] = []
    for item in value:
        if not isinstance(item, str):
            continue
        tag = item.strip()
        key = tag.lower()
        if not tag or key in seen:
            continue
        seen.add(key)
        tags.append(tag)
        if len(tags) >= MAX_TAGS:
            break
    return tags


def parse_tags(raw: str) -> list[str]:
    try:
        data = json.loads(extract_json(raw))
    except json.JSONDecodeError as exc:
        raise LLMOutputError("tags output was not valid JSON") from exc
    parsed = data.get("tags") if isinstance(data, dict) else data
    tags = normalize_tags(parsed)
    if not tags:
        raise LLMOutputError("tags output had no usable tags")
    return tags


def parse_post(raw: str) -> PostGenerationResponse:
    try:
        parsed = PostGenerationResponse.model_validate_json(extract_json(raw))
    except ValidationError as exc:
        raise LLMOutputError("post output was not valid post JSON") from exc
    title = parsed.title.strip()
    summary = parsed.summary.strip()
    body = sanitize_post_html(parsed.body)
    tags = normalize_tags(parsed.tags)
    if not title or not summary or not body.strip() or not tags:
        raise LLMOutputError("post output was incomplete")
    return PostGenerationResponse(title=title, body=body, summary=summary, tags=tags)
