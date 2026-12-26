from fastapi import Request

from ...platform.llm.interfaces import LLMProvider


def llm_provider(http_request: Request) -> LLMProvider:
    return http_request.app.state.llm
