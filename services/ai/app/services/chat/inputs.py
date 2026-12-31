from dataclasses import dataclass, field
from typing import NotRequired, TypedDict

from langsmith.client import Client

from ...platform.llm.interfaces import LLMProvider
from ...platform.rerank.interfaces import Reranker
from ...platform.vector.interfaces import PostIndex


@dataclass(frozen=True)
class HistoryTurn:
    role: str
    content: str


@dataclass(frozen=True)
class ChatInput:
    query: str
    history: list[HistoryTurn] = field(default_factory=list)
    top_k: int | None = None
    thread_id: str = ""


@dataclass(frozen=True)
class ChatResult:
    content: str
    cited_post_ids: list[str]


@dataclass(frozen=True)
class ChatEvent:
    delta: str = ""
    done: bool = False
    cited_post_ids: list[str] = field(default_factory=list)
    error: str = ""
    error_exc: Exception | None = None


@dataclass(frozen=True)
class GroundedPost:
    post_id: str
    title: str
    excerpts: tuple[str, ...]


class ChatState(TypedDict):
    query: str
    thread_id: str
    top_k: int
    summary: str
    history: list[HistoryTurn]
    rewritten_query: str
    posts: list[GroundedPost]
    retrieval_rounds: int
    judge_relevant: bool | None
    judge_post_count: int
    tool_calls_made: int
    answer: str
    cited_post_ids: list[str]
    deadline_at: NotRequired[float]


@dataclass(frozen=True)
class ChatDependencies:
    llm: LLMProvider
    post_index: PostIndex
    reranker: Reranker | None
    top_k_default: int
    max_history_turns: int
    max_history_chars: int
    max_context_chars: int
    judge_enabled: bool
    deadline_seconds: float = 120.0
    langsmith_client: Client | None = None
    langsmith_project: str | None = None
