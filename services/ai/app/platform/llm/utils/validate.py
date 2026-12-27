from ..errors import LLMOutputError


def ensure_text(text: str) -> None:
    if not text.strip():
        raise LLMOutputError("provider returned no text")
