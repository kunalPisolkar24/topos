import time
from typing import Any

import structlog
from botocore.exceptions import BotoCoreError, ClientError, ReadTimeoutError

from .errors import (
    LLMOutputError,
    LLMTimeoutError,
    LLMUnavailableError,
    client_error,
    stop_reason_error,
)

logger = structlog.get_logger(__name__)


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
            raise client_error(code) from exc
        except ReadTimeoutError as exc:
            logger.warning("llm call timed out", provider="bedrock")
            raise LLMTimeoutError("bedrock read timed out") from exc
        except (BotoCoreError, OSError) as exc:
            logger.warning("llm call unreachable", provider="bedrock", error=str(exc))
            raise LLMUnavailableError("bedrock unreachable") from exc

        stop_reason = str(response.get("stopReason", ""))
        error = stop_reason_error(stop_reason)
        if error is not None:
            raise error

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
