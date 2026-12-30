from ..errors import LLMOutputError
from ..interfaces import ToolReply


def ensure_text(text: str) -> None:
    if not text.strip():
        raise LLMOutputError("provider returned no text")


def ensure_reply_text_or_tool_calls(reply: ToolReply) -> None:
    if not reply.text.strip() and not reply.tool_requests:
        raise LLMOutputError("provider returned no text or tool requests")
