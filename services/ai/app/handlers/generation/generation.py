import json

import structlog
from fastapi import HTTPException, Request
from pydantic import ValidationError

from ...models.generation import (
    PostGenerationRequest,
    PostGenerationResponse,
    SummaryRequest,
    SummaryResponse,
    TagsRequest,
    TagsResponse,
)
from ...platform.llm.errors import (
    ContentFilteredError,
    LLMError,
    LLMOutputError,
    LLMTimeoutError,
    LLMUnavailableError,
)
from ...platform.llm.interfaces import LLMProvider
from ...platform.llm.prompts import (
    POST_PROMPT,
    SUMMARY_PROMPT,
    TAGS_PROMPT,
    styled_post_user_prompt,
)
from ...platform.llm.sanitize import sanitize_post_html
from ...platform.llm.text import clean_html, extract_json
from ...platform.llm.verify import (
    MAX_POST_ATTEMPTS,
    MAX_TAG_ATTEMPTS,
    repair_user_prompt,
    spec_for_length,
    verify_post,
)

logger = structlog.get_logger(__name__)

_SUMMARY_MAX_TOKENS = 1024
_TAGS_MAX_TOKENS = 512
_POST_MAX_TOKENS = 4096
_MAX_TAGS = 7


def _provider(http_request: Request) -> LLMProvider:
    return http_request.app.state.llm


def _http_error(exc: LLMError) -> HTTPException:
    if isinstance(exc, ContentFilteredError):
        return HTTPException(status_code=422, detail="content rejected by provider")
    if isinstance(exc, LLMTimeoutError):
        return HTTPException(status_code=504, detail="model timed out")
    if isinstance(exc, LLMUnavailableError):
        return HTTPException(status_code=503, detail="model unavailable")
    return HTTPException(status_code=502, detail="model returned unusable output")


def _complete(
    llm: LLMProvider,
    system: str,
    user: str,
    *,
    max_tokens: int,
    temperature: float,
) -> str:
    try:
        return llm.complete(
            system, user, max_tokens=max_tokens, temperature=temperature
        )
    except LLMOutputError:
        raise
    except LLMError as exc:
        raise _http_error(exc) from exc


def _normalize_tags(value: object) -> list[str]:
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
        if len(tags) >= _MAX_TAGS:
            break
    return tags


def _parse_tags(raw: str) -> list[str]:
    try:
        data = json.loads(extract_json(raw))
    except json.JSONDecodeError as exc:
        raise LLMOutputError("tags output was not valid JSON") from exc
    parsed = data.get("tags") if isinstance(data, dict) else data
    tags = _normalize_tags(parsed)
    if not tags:
        raise LLMOutputError("tags output had no usable tags")
    return tags


def _parse_post(raw: str) -> PostGenerationResponse:
    try:
        parsed = PostGenerationResponse.model_validate_json(extract_json(raw))
    except ValidationError as exc:
        raise LLMOutputError("post output was not valid post JSON") from exc
    title = parsed.title.strip()
    summary = parsed.summary.strip()
    body = sanitize_post_html(parsed.body)
    tags = _normalize_tags(parsed.tags)
    if not title or not summary or not body.strip() or not tags:
        raise LLMOutputError("post output was incomplete")
    return PostGenerationResponse(title=title, body=body, summary=summary, tags=tags)


def create_summary(request: SummaryRequest, http_request: Request) -> SummaryResponse:
    text = clean_html(request.text)
    if not text:
        raise HTTPException(status_code=422, detail="text has no readable content")
    try:
        summary = _complete(
            _provider(http_request),
            SUMMARY_PROMPT,
            text,
            max_tokens=_SUMMARY_MAX_TOKENS,
            temperature=0.2,
        )
    except LLMOutputError as exc:
        raise HTTPException(
            status_code=502, detail="model returned unusable output"
        ) from exc
    return SummaryResponse(summary=summary.strip())


def create_tags(request: TagsRequest, http_request: Request) -> TagsResponse:
    body = clean_html(request.body)
    if not body:
        raise HTTPException(status_code=422, detail="body has no readable content")
    llm = _provider(http_request)
    content = f"Title: {request.title}\nBody: {body}"
    user_prompt = content
    for attempt in range(1, MAX_TAG_ATTEMPTS + 1):
        try:
            raw = _complete(
                llm,
                TAGS_PROMPT,
                user_prompt,
                max_tokens=_TAGS_MAX_TOKENS,
                temperature=0.2,
            )
            return TagsResponse(tags=_parse_tags(raw))
        except LLMOutputError:
            if attempt >= MAX_TAG_ATTEMPTS:
                raise HTTPException(
                    status_code=502, detail="model returned unusable output"
                )
            user_prompt = (
                f"{content}\n\n"
                "Your previous answer was not a raw JSON array of strings. "
                "Return ONLY a raw JSON array of strings, no explanation."
            )
    raise HTTPException(status_code=502, detail="model returned unusable output")


def generate_post(
    request: PostGenerationRequest, http_request: Request
) -> PostGenerationResponse:
    llm = _provider(http_request)
    length_name = request.length.name if request.length is not None else ""
    spec = spec_for_length(length_name)
    original_prompt = styled_post_user_prompt(
        request.prompt,
        audience=request.audience.name if request.audience is not None else "",
        tone=request.tone.name if request.tone is not None else "",
        length=length_name,
        structure=request.structure.name if request.structure is not None else "",
        keywords=request.keywords,
        key_points=request.key_points,
    )
    user_prompt = original_prompt
    best: PostGenerationResponse | None = None
    issues: list[str] = []
    for attempt in range(1, MAX_POST_ATTEMPTS + 1):
        try:
            raw = _complete(
                llm,
                POST_PROMPT,
                user_prompt,
                max_tokens=_POST_MAX_TOKENS,
                temperature=0.7,
            )
            candidate = _parse_post(raw)
        except LLMOutputError:
            issues = ["previous output was truncated, empty, or not valid post JSON"]
        else:
            best = candidate
            issues = verify_post(candidate.body, spec)
            if not issues:
                return candidate
        logger.warning(
            "generated post needs repair",
            attempt=attempt,
            issues=issues,
        )
        if attempt < MAX_POST_ATTEMPTS:
            user_prompt = repair_user_prompt(original_prompt, spec, issues)
    if best is not None:
        logger.warning("generated post returned best-effort", issues=issues)
        return best
    raise HTTPException(status_code=502, detail="model returned unusable output")
