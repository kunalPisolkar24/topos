from fastapi import Request

from ...platform.llm.interfaces import LLMProvider
from ...platform.vector.interfaces import PostIndex


def llm_provider(http_request: Request) -> LLMProvider:
    return http_request.app.state.llm


def post_index_provider(http_request: Request) -> PostIndex:
    return http_request.app.state.post_index
