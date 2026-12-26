import time
from typing import Any

import structlog
from botocore.exceptions import BotoCoreError, ClientError, ReadTimeoutError

from .errors import (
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


def _map_client_error(code: str) -> LLMError:
    if code in _REJECTED_CODES:
        return LLMRejectedError(f"bedrock rejected the request ({code})")
    if code == "ModelTimeoutException":
        return LLMTimeoutError(f"bedrock model timed out ({code})")
    if code in ("ThrottlingException", "ServiceUnavailableException"):
        return LLMUnavailableError(f"bedrock unavailable ({code})")
    if code == "InternalServerException":
        return LLMUnavailableError(f"bedrock internal error ({code})")
    return LLMRejectedError(f"bedrock request failed ({code})")


class BedrockLLM:
    def __init__(self, client: Any, model_id: str) -> None:
        self._client = client
        self._model_id = model_id

    def complete(
        self, system: str, user: str, *, max_tokens: int, temperature: float
    ) -> str:
        start = time.perf_counter()
        try:
            response = self._client.converse(
                modelId=self._model_id,
                system=[{"text": system}],
                messages=[{"role": "user", "content": [{"text": user}]}],
                inferenceConfig={
                    "maxTokens": max_tokens,
                    "temperature": temperature,
                },
            )
        except ClientError as exc:
            code = str(exc.response.get("Error", {}).get("Code", ""))
            logger.warning("llm call failed", provider="bedrock", error_code=code)
            raise _map_client_error(code) from exc
        except ReadTimeoutError as exc:
            logger.warning("llm call timed out", provider="bedrock")
            raise LLMTimeoutError("bedrock read timed out") from exc
        except (BotoCoreError, OSError) as exc:
            logger.warning("llm call unreachable", provider="bedrock", error=str(exc))
            raise LLMUnavailableError("bedrock unreachable") from exc

        stop_reason = str(response.get("stopReason", ""))
        if stop_reason in _CONTENT_FILTERED_STOPS:
            raise ContentFilteredError(f"provider refused the prompt ({stop_reason})")
        if stop_reason == "max_tokens":
            raise LLMOutputError("provider output truncated (max_tokens)")
        if stop_reason not in ("", "end_turn", "stop_sequence"):
            raise LLMOutputError(f"unexpected stop reason ({stop_reason})")

        message = response.get("output", {}).get("message", {})
        blocks = message.get("content", []) if isinstance(message, dict) else []
        text = "".join(
            str(block.get("text", "")) for block in blocks if isinstance(block, dict)
        )
        if not text.strip():
            raise LLMOutputError("provider returned no text")

        usage = response.get("usage", {}) if isinstance(response, dict) else {}
        logger.info(
            "llm completion",
            provider="bedrock",
            model=self._model_id,
            stop_reason=stop_reason,
            input_tokens=usage.get("inputTokens"),
            output_tokens=usage.get("outputTokens"),
            latency_ms=round((time.perf_counter() - start) * 1000),
        )
        return text
