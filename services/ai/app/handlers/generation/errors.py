from fastapi import HTTPException

from ...platform.llm.errors import (
    ContentFilteredError,
    LLMError,
    LLMTimeoutError,
    LLMUnavailableError,
)


def to_http_error(exc: LLMError) -> HTTPException:
    if isinstance(exc, ContentFilteredError):
        return HTTPException(status_code=422, detail="content rejected by provider")
    if isinstance(exc, LLMTimeoutError):
        return HTTPException(status_code=504, detail="model timed out")
    if isinstance(exc, LLMUnavailableError):
        return HTTPException(status_code=503, detail="model unavailable")
    return unusable_output()


def unusable_output() -> HTTPException:
    return HTTPException(status_code=502, detail="model returned unusable output")


def empty_content(field: str) -> HTTPException:
    return HTTPException(status_code=422, detail=f"{field} has no readable content")
