import structlog
from fastapi import Request

from ...models.generation import (
    PostGenerationRequest,
    PostGenerationResponse,
    SummaryRequest,
    SummaryResponse,
    TagsRequest,
    TagsResponse,
)
from ...platform.llm.errors import LLMError, LLMOutputError
from ...platform.llm.interfaces import LLMProvider
from ...platform.llm.prompts import (
    POST_PROMPT,
    SUMMARY_PROMPT,
    TAGS_PROMPT,
    styled_post_user_prompt,
)
from ...platform.llm.text import clean_html
from ...platform.llm.verify import (
    MAX_POST_ATTEMPTS,
    MAX_TAG_ATTEMPTS,
    repair_user_prompt,
    spec_for_length,
    verify_post,
)
from .constants import POST_MAX_TOKENS, SUMMARY_MAX_TOKENS, TAGS_MAX_TOKENS
from .errors import empty_content, to_http_error, unusable_output
from .parse import parse_post, parse_tags

logger = structlog.get_logger(__name__)


def _provider(http_request: Request) -> LLMProvider:
    return http_request.app.state.llm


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
        raise to_http_error(exc) from exc


def create_summary(request: SummaryRequest, http_request: Request) -> SummaryResponse:
    text = clean_html(request.text)
    if not text:
        raise empty_content("text")
    try:
        summary = _complete(
            _provider(http_request),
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
    llm = _provider(http_request)
    content = f"Title: {request.title}\nBody: {body}"
    user_prompt = content
    for attempt in range(1, MAX_TAG_ATTEMPTS + 1):
        try:
            raw = _complete(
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
    raise unusable_output()
