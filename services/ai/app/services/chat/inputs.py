from dataclasses import dataclass, field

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
