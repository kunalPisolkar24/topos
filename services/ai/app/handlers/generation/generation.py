import time

import structlog
from fastapi import Request

from ...models.generation.generation import (
    PostGenerationRequest,
    PostGenerationResponse,
    SummaryRequest,
    SummaryResponse,
    TagsRequest,
    TagsResponse,
)
from ...platform.llm.constants import MAX_POST_ATTEMPTS, MAX_TAG_ATTEMPTS
from ...platform.llm.errors import LLMOutputError, LLMTimeoutError
from ...platform.llm.prompts import (
    POST_PROMPT,
    SUMMARY_PROMPT,
    TAGS_PROMPT,
    styled_post_user_prompt,
)
from ...platform.llm.utils.text import clean_html
from ...platform.llm.verify import repair_user_prompt, spec_for_length, verify_post
from ..utils.provider import llm_provider
from .constants import POST_MAX_TOKENS, SUMMARY_MAX_TOKENS, TAGS_MAX_TOKENS
from .errors import empty_content, to_http_error, unusable_output
from .parse import parse_post, parse_tags
from .utils.complete import llm_complete

logger = structlog.get_logger(__name__)


def _generation_deadline(http_request: Request) -> float:
    settings = getattr(http_request.app.state, "settings", None)
    timeout = getattr(settings, "bedrock_timeout_seconds", 60.0)
    return time.monotonic() + float(timeout) * 2


def create_summary(request: SummaryRequest, http_request: Request) -> SummaryResponse:
    text = clean_html(request.text)
    if not text:
        raise empty_content("text")
    try:
        summary = llm_complete(
            llm_provider(http_request),
            SUMMARY_PROMPT,
            text,
            max_tokens=SUMMARY_MAX_TOKENS,
            temperature=0.2,
        )
    except LLMOutputError as exc:
        raise unusable_output() from exc
    return SummaryResponse(summary=summary.strip())


def create_tags(request: TagsRequest, http_request: Request) -> TagsResponse:
    body = clean_html(request.body)
    if not body:
        raise empty_content("body")
    llm = llm_provider(http_request)
    content = f"Title: {request.title}\nBody: {body}"
    user_prompt = content
    deadline = _generation_deadline(http_request)
    for attempt in range(1, MAX_TAG_ATTEMPTS + 1):
        if attempt > 1 and time.monotonic() >= deadline:
            raise to_http_error(LLMTimeoutError("generation deadline exceeded"))
        try:
            raw = llm_complete(
                llm,
                TAGS_PROMPT,
                user_prompt,
                max_tokens=TAGS_MAX_TOKENS,
                temperature=0.2,
            )
            return TagsResponse(tags=parse_tags(raw))
        except LLMOutputError:
            if attempt >= MAX_TAG_ATTEMPTS:
                raise unusable_output()
            user_prompt = (
                f"{content}\n\n"
                "Your previous answer was not a raw JSON array of strings. "
                "Return ONLY a raw JSON array of strings, no explanation."
            )
    raise unusable_output()


def generate_post(
    request: PostGenerationRequest, http_request: Request
) -> PostGenerationResponse:
    llm = llm_provider(http_request)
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
    deadline = _generation_deadline(http_request)
    for attempt in range(1, MAX_POST_ATTEMPTS + 1):
        if attempt > 1 and time.monotonic() >= deadline:
            break
        try:
            raw = llm_complete(
                llm,
                POST_PROMPT,
                user_prompt,
                max_tokens=POST_MAX_TOKENS,
                temperature=0.7,
            )
            candidate = parse_post(raw)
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
    if time.monotonic() >= deadline:
        raise to_http_error(LLMTimeoutError("generation deadline exceeded"))
    raise unusable_output()
