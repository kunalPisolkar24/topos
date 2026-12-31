from collections.abc import Callable
from dataclasses import dataclass, field

from fastapi import FastAPI
from langsmith.client import Client

from ..config.settings import Settings
from ..config.types import DeploymentEnvironment
from ..platform.db.interfaces import Db
from ..platform.embedding.interfaces import EmbeddingProvider
from ..platform.llm.interfaces import LLMProvider
from ..platform.observability.interfaces import Observability
from ..platform.rerank.interfaces import Reranker
from ..platform.vector.interfaces import PostIndex
from ..services.chat.interfaces import ChatService
from ..services.feed.interfaces import FeedService
from ..services.interaction_events.interfaces import InteractionEventService
from ..services.post_index_events.interfaces import PostIndexEventService
from .utils.closers import Closer, drain_closers


@dataclass
class BootState:
    flick: DeploymentEnvironment
    settings: Settings
    langsmith_client: Client | None = None
    llm: LLMProvider | None = None
    embedder: EmbeddingProvider | None = None
    db: Db | None = None
    post_index: PostIndex | None = None
    post_index_events: PostIndexEventService | None = None
    interaction_events: InteractionEventService | None = None
    feed: FeedService | None = None
    reranker: Reranker | None = None
    chat: ChatService | None = None
    observability: Observability | None = None
    _closers: list[Closer] = field(default_factory=list, init=False, repr=False)

    def add_closer(self, name: str, close: Callable[[], None]) -> None:
        self._closers.append((name, close))

    def attach(self, app: FastAPI) -> None:
        app.state.settings = self.settings
        app.state.llm = self.llm
        app.state.db = self.db
        app.state.post_index = self.post_index
        app.state.post_index_events = self.post_index_events
        app.state.interaction_events = self.interaction_events
        app.state.feed = self.feed
        app.state.chat = self.chat
        app.state.observability = self.observability

    def shutdown(self) -> None:
        drain_closers(self._closers)
