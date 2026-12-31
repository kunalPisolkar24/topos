import time

import structlog

from ....platform.llm.errors import LLMError, LLMTimeoutError
from ....platform.llm.interfaces import LLMProvider
from ..inputs import ChatState

logger = structlog.get_logger(__name__)


def check_deadline(state: ChatState) -> None:
    deadline_at = state.get("deadline_at")
    if deadline_at is not None and time.monotonic() >= deadline_at:
        raise LLMTimeoutError("chat deadline exceeded")


def history_tuples(state: ChatState) -> list[tuple[str, str]]:
    return [(turn.role, turn.content) for turn in state["history"]]


def complete_or_warn(
    llm: LLMProvider,
    system: str,
    user: str,
    *,
    max_tokens: int,
    thread_id: str,
    warning: str,
) -> str | None:
    try:
        return llm.complete(system, user, max_tokens=max_tokens, temperature=0.0)
    except LLMError as exc:
        logger.warning(warning, thread_id=thread_id, error=str(exc))
        return None
