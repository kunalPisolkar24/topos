from collections.abc import Iterator
from contextlib import contextmanager

import structlog
from botocore.exceptions import BotoCoreError, ClientError, ReadTimeoutError

from ..errors import (
    ContentFilteredError,
    LLMError,
    LLMOutputError,
    LLMRejectedError,
    LLMTimeoutError,
    LLMUnavailableError,
)

logger = structlog.get_logger(__name__)

_REJECTED_CODES = {
    "AccessDeniedException",
    "ResourceNotFoundException",
    "ValidationException",
}
_CONTENT_FILTERED_STOPS = {"content_filtered", "guardrail_intervened"}


def client_error(code: str) -> LLMError:
    if code in _REJECTED_CODES:
        return LLMRejectedError(f"bedrock rejected the request ({code})")
    if code == "ModelTimeoutException":
        return LLMTimeoutError(f"bedrock model timed out ({code})")
    if code in ("ThrottlingException", "ServiceUnavailableException"):
        return LLMUnavailableError(f"bedrock unavailable ({code})")
    if code == "InternalServerException":
        return LLMUnavailableError(f"bedrock internal error ({code})")
    return LLMRejectedError(f"bedrock request failed ({code})")


def stop_reason_error(stop_reason: str) -> LLMError | None:
    if stop_reason in _CONTENT_FILTERED_STOPS:
        return ContentFilteredError(f"provider refused the prompt ({stop_reason})")
    if stop_reason == "max_tokens":
        return LLMOutputError("provider output truncated (max_tokens)")
    if stop_reason not in ("", "end_turn", "stop_sequence"):
        return LLMOutputError(f"unexpected stop reason ({stop_reason})")
    return None


def ensure_stop_reason(stop_reason: str) -> None:
    error = stop_reason_error(stop_reason)
    if error is not None:
        raise error


@contextmanager
def provider_errors() -> Iterator[None]:
    try:
        yield
    except ClientError as exc:
        code = str(exc.response.get("Error", {}).get("Code", ""))
        logger.warning("llm call failed", provider="bedrock", error_code=code)
        raise client_error(code) from exc
    except ReadTimeoutError as exc:
        logger.warning("llm call timed out", provider="bedrock")
        raise LLMTimeoutError("bedrock read timed out") from exc
    except (BotoCoreError, OSError) as exc:
        logger.warning("llm call unreachable", provider="bedrock", error=str(exc))
        raise LLMUnavailableError("bedrock unreachable") from exc
