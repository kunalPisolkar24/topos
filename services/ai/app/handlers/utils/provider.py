from fastapi import Request

from ...platform.llm.interfaces import LLMProvider
from ...platform.postgres.interfaces import Postgres
from ...platform.vector.interfaces import PostIndex
from ...services.chat.interfaces import ChatService
from ...services.feed.interfaces import FeedService
from ...services.interaction_events.interfaces import InteractionEventService
from ...services.post_index_events.interfaces import PostIndexEventService


def llm_provider(http_request: Request) -> LLMProvider:
    return http_request.app.state.llm


def post_index_provider(http_request: Request) -> PostIndex:
    return http_request.app.state.post_index


def postgres_provider(http_request: Request) -> Postgres:
    return http_request.app.state.postgres


def post_index_event_provider(http_request: Request) -> PostIndexEventService:
    return http_request.app.state.post_index_events


def interaction_event_provider(http_request: Request) -> InteractionEventService:
    return http_request.app.state.interaction_events


def feed_provider(http_request: Request) -> FeedService:
    return http_request.app.state.feed


def chat_provider(http_request: Request) -> ChatService:
    return http_request.app.state.chat
