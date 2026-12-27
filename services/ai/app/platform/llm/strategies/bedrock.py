import time

import structlog

from ..adapters.interfaces import LLMAdapter
from ..utils.validate import ensure_text

logger = structlog.get_logger(__name__)


class BedrockStrategy:
    def __init__(self, adapter: LLMAdapter, *, model_id: str) -> None:
        self._adapter = adapter
        self._model_id = model_id

    def complete(
        self, system: str, user: str, *, max_tokens: int, temperature: float
    ) -> str:
        start = time.perf_counter()
        completion = self._adapter.complete(
            system, user, max_tokens=max_tokens, temperature=temperature
        )
        ensure_text(completion.text)
        logger.info(
            "llm completion",
            provider="bedrock",
            model=self._model_id,
            stop_reason=completion.stop_reason,
            input_tokens=completion.input_tokens,
            output_tokens=completion.output_tokens,
            latency_ms=round((time.perf_counter() - start) * 1000),
        )
        return completion.text
