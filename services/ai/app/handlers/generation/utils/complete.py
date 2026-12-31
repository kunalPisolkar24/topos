from ....platform.llm.errors import LLMError, LLMOutputError
from ....platform.llm.interfaces import LLMProvider
from ...utils.errors import llm_to_http_error


def llm_complete(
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
        raise llm_to_http_error(exc) from exc
