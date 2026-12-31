from datetime import timedelta

from ..config.settings import Settings
from ..platform.db.interfaces import Db
from ..platform.llm.interfaces import LLMProvider
from ..platform.vector.interfaces import PostIndex
from ..repository.interaction_events.interaction_events import (
    DbInteractionEventRepository,
)
from ..repository.post_index_events.post_index_events import (
    DbPostIndexEventRepository,
)
from ..repository.user_taste.user_taste import DbUserTasteRepository
from ..services.chat.chat import ChatServiceImpl
from ..services.chat.inputs import ChatDependencies
from ..services.chat.interfaces import ChatService
from ..services.feed.feed import FeedServiceImpl
from ..services.feed.inputs import FeedDependencies
from ..services.feed.interfaces import FeedService
from ..services.interaction_events.inputs import InteractionEventDependencies
from ..services.interaction_events.interaction_events import (
    InteractionEventServiceImpl,
)
from ..services.interaction_events.interfaces import InteractionEventService
from ..services.post_index_events.inputs import PostIndexEventDependencies
from ..services.post_index_events.interfaces import PostIndexEventService
from ..services.post_index_events.post_index_events import (
    PostIndexEventServiceImpl,
)
from ..services.user_taste.inputs import UserTasteDependencies
from ..services.user_taste.user_taste import UserTasteRecorder
from .state import BootState


def _db(state: BootState) -> Db:
    if state.db is None:
        raise RuntimeError("boot state is missing db")
    return state.db


def _post_index(state: BootState) -> PostIndex:
    if state.post_index is None:
        raise RuntimeError("boot state is missing post_index")
    return state.post_index


def _llm(state: BootState) -> LLMProvider:
    if state.llm is None:
        raise RuntimeError("boot state is missing llm")
    return state.llm


def build_user_taste_repository(db: Db, settings: Settings) -> DbUserTasteRepository:
    return DbUserTasteRepository(
        db,
        embedding_model=settings.embedding_model,
        tag_weight_cap=settings.profile_tag_weight_cap,
        max_tags=settings.profile_max_tags,
        seen_cap=settings.profile_seen_cap,
    )


def build_post_index_event_service(
    settings: Settings, state: BootState
) -> PostIndexEventService:
    return PostIndexEventServiceImpl(
        PostIndexEventDependencies(
            events=DbPostIndexEventRepository(_db(state)),
            post_index=_post_index(state),
            lease=timedelta(seconds=settings.post_index_claim_lease_seconds),
        )
    )


def build_interaction_event_service(
    settings: Settings, state: BootState
) -> InteractionEventService:
    recorder = UserTasteRecorder(
        UserTasteDependencies(
            post_index=_post_index(state),
            profiles=build_user_taste_repository(_db(state), settings),
            view_weight=settings.profile_view_weight,
            like_weight=settings.profile_like_weight,
            save_weight=settings.profile_save_weight,
        )
    )
    return InteractionEventServiceImpl(
        InteractionEventDependencies(
            events=DbInteractionEventRepository(_db(state)),
            recorder=recorder,
            lease=timedelta(seconds=settings.interaction_claim_lease_seconds),
        )
    )


def build_feed_service(settings: Settings, state: BootState) -> FeedService:
    return FeedServiceImpl(
        FeedDependencies(
            profiles=build_user_taste_repository(_db(state), settings),
            post_index=_post_index(state),
            embedding_model=settings.embedding_model,
            vector_size=settings.qdrant_vector_size,
            default_recency_days=settings.feed_recency_days,
            fresh_recency_days=settings.feed_fresh_recency_days,
            window=settings.feed_window,
            explorer_interval=settings.feed_explorer_interval,
        )
    )


def build_chat_service(settings: Settings, state: BootState) -> ChatService:
    return ChatServiceImpl(
        ChatDependencies(
            llm=_llm(state),
            post_index=_post_index(state),
            reranker=state.reranker,
            top_k_default=settings.chat_top_k_default,
            max_history_turns=settings.chat_max_history_turns,
            max_history_chars=settings.chat_max_history_chars,
            max_context_chars=settings.chat_max_context_chars,
            judge_enabled=settings.chat_judge_enabled,
            deadline_seconds=settings.bedrock_timeout_seconds * 2,
            langsmith_client=state.langsmith_client,
            langsmith_project=settings.langsmith_project,
        )
    )
