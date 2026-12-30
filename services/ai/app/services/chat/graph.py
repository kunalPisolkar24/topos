import json
import re
import time
from typing import Any, NotRequired, TypedDict

import structlog
from langgraph.config import get_stream_writer
from langgraph.graph import END, START, StateGraph
from langgraph.graph.state import CompiledStateGraph

from ...platform.embedding.errors import EmbeddingError
from ...platform.llm.errors import LLMError, LLMTimeoutError
from ...platform.llm.interfaces import LLMProvider, ToolRequest, ToolSpec, TurnMessage
from ...platform.llm.prompts import (
    CHAT_SYSTEM_PROMPT,
    EXPAND_QUERY_PROMPT,
    JUDGE_RELEVANCE_PROMPT,
    REWRITE_QUERY_PROMPT,
    TOOL_AGENT_PROMPT,
    chat_user_prompt,
    judge_user_prompt,
    rewrite_query_user_prompt,
)
from ...platform.llm.utils.text import extract_json
from ...platform.rerank.errors import RerankError
from ...platform.rerank.interfaces import Reranker
from ...platform.vector.errors import VectorStoreError
from ...platform.vector.inputs import ChunkHit
from ...platform.vector.interfaces import PostIndex
from .constants import (
    ANSWER_MAX_TOKENS,
    CHUNK_OVERFETCH_FACTOR,
    EXPAND_MAX_TOKENS,
    JUDGE_MAX_TOKENS,
    MAX_CHUNKS_PER_POST,
    MAX_CITED_POSTS,
    MAX_RETRIEVAL_ROUNDS,
    MAX_TOOL_CALLS,
    NOT_FOUND_TEXT,
    READ_POST_CHARS,
    REWRITE_MAX_TOKENS,
    TOOL_MAX_TOKENS,
    TOOL_RESULT_CHARS,
)
from .inputs import ChatDependencies, GroundedPost, HistoryTurn

logger = structlog.get_logger(__name__)

_CITATION_RE = re.compile(r"\[(\d+)\]")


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


TOOL_SPECS: list[ToolSpec] = [
    ToolSpec(
        name="search_posts",
        description="Search indexed blog posts by a text query.",
        input_schema={
            "type": "object",
            "properties": {
                "query": {"type": "string"},
                "limit": {"type": "integer"},
            },
            "required": ["query"],
        },
    ),
    ToolSpec(
        name="related_posts",
        description="Find posts related to a known post id.",
        input_schema={
            "type": "object",
            "properties": {
                "post_id": {"type": "string"},
                "limit": {"type": "integer"},
            },
            "required": ["post_id"],
        },
    ),
    ToolSpec(
        name="read_post",
        description="Read the full text of a post by its post_id.",
        input_schema={
            "type": "object",
            "properties": {"post_id": {"type": "string"}},
            "required": ["post_id"],
        },
    ),
]


def _check_deadline(state: ChatState) -> None:
    deadline_at = state.get("deadline_at")
    if deadline_at is not None and time.monotonic() >= deadline_at:
        raise LLMTimeoutError("chat deadline exceeded")


def _history_tuples(state: ChatState) -> list[tuple[str, str]]:
    return [(turn.role, turn.content) for turn in state["history"]]


def _excerpt(hit: ChunkHit) -> str:
    if hit.heading:
        return f"{hit.heading}: {hit.text}"
    return hit.text


def _select_posts(hits: list[ChunkHit], *, top_k: int) -> list[GroundedPost]:
    grouped: dict[str, GroundedPost] = {}
    for hit in hits:
        excerpt = _excerpt(hit)
        existing = grouped.get(hit.post_id)
        if existing is None:
            if len(grouped) >= top_k:
                continue
            grouped[hit.post_id] = GroundedPost(
                post_id=hit.post_id, title=hit.title, excerpts=(excerpt,)
            )
        elif (
            excerpt not in existing.excerpts
            and len(existing.excerpts) < MAX_CHUNKS_PER_POST
        ):
            grouped[hit.post_id] = GroundedPost(
                post_id=existing.post_id,
                title=existing.title,
                excerpts=(*existing.excerpts, excerpt),
            )
    return list(grouped.values())


def _merge_posts(
    existing: list[GroundedPost], hits: list[ChunkHit]
) -> list[GroundedPost]:
    merged: dict[str, GroundedPost] = {post.post_id: post for post in existing}
    order = [post.post_id for post in existing]
    for hit in hits:
        excerpt = _excerpt(hit)
        current = merged.get(hit.post_id)
        if current is None:
            merged[hit.post_id] = GroundedPost(
                post_id=hit.post_id, title=hit.title, excerpts=(excerpt,)
            )
            order.append(hit.post_id)
        elif excerpt not in current.excerpts:
            merged[hit.post_id] = GroundedPost(
                post_id=current.post_id,
                title=current.title,
                excerpts=(*current.excerpts, excerpt),
            )
    return [merged[post_id] for post_id in order]


def _budget_posts(posts: list[GroundedPost], budget: int) -> list[GroundedPost]:
    selected: list[GroundedPost] = []
    remaining = budget
    for post in posts:
        body = "\n".join(post.excerpts)
        cost = len(post.title) + len(body) + 16
        if cost <= remaining:
            selected.append(post)
            remaining -= cost
            continue
        if not selected:
            room = max(0, remaining - len(post.title) - 16)
            truncated = body[:room]
            if truncated:
                selected.append(
                    GroundedPost(
                        post_id=post.post_id, title=post.title, excerpts=(truncated,)
                    )
                )
                break
        continue
    return selected


def _numbered(posts: list[GroundedPost]) -> list[tuple[str, str]]:
    return [(post.title, "\n".join(post.excerpts)) for post in posts]


def _rerank_hits(
    reranker: Reranker | None, query: str, hits: list[ChunkHit]
) -> list[ChunkHit]:
    if reranker is None or not hits:
        return hits
    documents = [
        f"{hit.title}\n{hit.heading}\n{hit.text}"
        if hit.heading
        else f"{hit.title}\n{hit.text}"
        for hit in hits
    ]
    try:
        scores = reranker.rerank(query, documents)
    except RerankError as exc:
        logger.warning("chat rerank unavailable", error=str(exc))
        return hits
    order = sorted(range(len(hits)), key=lambda index: scores[index], reverse=True)
    return [hits[index] for index in order]


def _cited_post_ids(answer: str, posts: list[GroundedPost]) -> list[str]:
    cited: list[str] = []
    for match in _CITATION_RE.finditer(answer):
        index = int(match.group(1)) - 1
        if 0 <= index < len(posts):
            post_id = posts[index].post_id
            if post_id not in cited and len(cited) < MAX_CITED_POSTS:
                cited.append(post_id)
    return cited


def _format_tool_error(name: str, detail: str) -> str:
    return json.dumps({"error": f"{name} failed: {detail}"})


def _clamp_limit(value: Any) -> int:
    try:
        limit = int(value)
    except (TypeError, ValueError):
        return 3
    return min(max(limit, 1), 5)


def _text_arg(arguments: dict[str, Any], key: str) -> str:
    value = arguments.get(key)
    return value.strip() if isinstance(value, str) else ""


def _format_tool_posts(hits: list[ChunkHit], *, limit: int) -> str:
    posts = _select_posts(hits, top_k=limit)
    if not posts:
        return "(no matching posts)"
    blocks: list[str] = []
    for post in posts:
        excerpts = "\n".join(excerpt[:TOOL_RESULT_CHARS] for excerpt in post.excerpts)
        blocks.append(f"[{post.post_id}] {post.title}\n{excerpts}")
    return "\n\n".join(blocks)[:READ_POST_CHARS]


def _run_tool(
    request: ToolRequest,
    post_index: PostIndex,
    reranker: Reranker | None,
) -> tuple[str, list[ChunkHit]]:
    try:
        if request.name == "search_posts":
            query = _text_arg(request.arguments, "query")
            if not query:
                return _format_tool_error(request.name, "query is required"), []
            limit = _clamp_limit(request.arguments.get("limit"))
            hits = post_index.search_chunks(query, limit=limit * CHUNK_OVERFETCH_FACTOR)
            hits = _rerank_hits(reranker, query, hits)
            return _format_tool_posts(hits, limit=limit), hits
        if request.name == "related_posts":
            post_id = _text_arg(request.arguments, "post_id")
            if not post_id:
                return _format_tool_error(request.name, "post_id is required"), []
            limit = _clamp_limit(request.arguments.get("limit"))
            hits: list[ChunkHit] = []
            for related_id in post_index.related(post_id)[:limit]:
                hits.extend(post_index.get_post_chunks(related_id)[:1])
            return _format_tool_posts(hits, limit=limit), hits
        if request.name == "read_post":
            post_id = _text_arg(request.arguments, "post_id")
            if not post_id:
                return _format_tool_error(request.name, "post_id is required"), []
            chunks = post_index.get_post_chunks(post_id)
            if not chunks:
                return _format_tool_error(request.name, "post not found"), []
            title = chunks[0].title or post_id
            text = "\n".join(_excerpt(chunk) for chunk in chunks)[:READ_POST_CHARS]
            return f"[{post_id}] {title}\n{text}", chunks
        return _format_tool_error(request.name, "unknown tool"), []
    except (EmbeddingError, VectorStoreError) as exc:
        logger.warning("chat tool failed", tool=request.name, error=str(exc))
        return _format_tool_error(request.name, str(exc)), []


def _make_rewrite_node(llm: LLMProvider):
    def rewrite_query(state: ChatState) -> dict[str, Any]:
        _check_deadline(state)
        rounds = state["retrieval_rounds"]
        history = _history_tuples(state)
        if rounds == 0 and not history and not state["summary"]:
            return {"rewritten_query": state["query"]}
        if rounds > 0:
            prompt = EXPAND_QUERY_PROMPT
            max_tokens = EXPAND_MAX_TOKENS
        else:
            prompt = REWRITE_QUERY_PROMPT
            max_tokens = REWRITE_MAX_TOKENS
        fallback = state["rewritten_query"] or state["query"]
        try:
            rewritten = llm.complete(
                prompt,
                rewrite_query_user_prompt(state["query"], history, state["summary"]),
                max_tokens=max_tokens,
                temperature=0.0,
            )
        except LLMError as exc:
            logger.warning(
                "chat query rewrite failed",
                thread_id=state["thread_id"],
                error=str(exc),
            )
            return {"rewritten_query": fallback}
        rewritten = rewritten.strip()
        return {"rewritten_query": rewritten if rewritten else fallback}

    return rewrite_query


def _make_retrieve_node(post_index: PostIndex, reranker: Reranker | None):
    def retrieve(state: ChatState) -> dict[str, Any]:
        query = state["rewritten_query"] or state["query"]
        hits = post_index.search_chunks(
            query, limit=state["top_k"] * CHUNK_OVERFETCH_FACTOR
        )
        hits = _rerank_hits(reranker, query, hits)
        posts = _select_posts(hits, top_k=state["top_k"])
        logger.info(
            "chat retrieved",
            thread_id=state["thread_id"],
            posts=len(posts),
            rounds=state["retrieval_rounds"] + 1,
        )
        return {
            "posts": posts,
            "retrieval_rounds": state["retrieval_rounds"] + 1,
        }

    return retrieve


def _parse_judge_verdict(raw: str, post_count: int) -> bool | None:
    try:
        data = json.loads(extract_json(raw))
    except (ValueError, TypeError):
        return None
    if not isinstance(data, dict):
        return None
    relevant = data.get("relevant")
    if relevant is False:
        return False
    if relevant is True:
        evidence = data.get("evidence_post_index")
        if (
            isinstance(evidence, int)
            and not isinstance(evidence, bool)
            and 1 <= evidence <= post_count
        ):
            return True
    return None


def _make_judge_node(llm: LLMProvider):
    def judge_relevance(state: ChatState) -> dict[str, Any]:
        _check_deadline(state)
        posts = state["posts"]
        relevant: bool | None
        try:
            raw = llm.complete(
                JUDGE_RELEVANCE_PROMPT,
                judge_user_prompt(state["query"], _numbered(posts)),
                max_tokens=JUDGE_MAX_TOKENS,
                temperature=0.0,
            )
            relevant = _parse_judge_verdict(raw, len(posts))
        except LLMError as exc:
            logger.warning(
                "chat judge unavailable", thread_id=state["thread_id"], error=str(exc)
            )
            relevant = None
        if relevant is None:
            logger.warning(
                "chat judge verdict unusable, proceeding",
                thread_id=state["thread_id"],
            )
            relevant = True
        logger.info(
            "chat judge verdict",
            thread_id=state["thread_id"],
            relevant=relevant,
            posts=len(posts),
        )
        return {"judge_relevant": relevant, "judge_post_count": len(posts)}

    return judge_relevance


def _make_tool_loop_node(
    llm: LLMProvider,
    post_index: PostIndex,
    reranker: Reranker | None,
    max_context_chars: int,
):
    def tool_loop(state: ChatState) -> dict[str, Any]:
        posts = list(state["posts"])
        initial_posts = list(posts)
        made = state["tool_calls_made"]
        system = TOOL_AGENT_PROMPT
        if state["judge_relevant"] is False:
            system += (
                "\nThe initial excerpts were judged not to answer the "
                "question, so search again with different wording."
            )
        contexts = _numbered(_budget_posts(posts, max_context_chars))
        transcript: list[TurnMessage] = [
            TurnMessage(
                role="user",
                text=chat_user_prompt(
                    state["query"],
                    _history_tuples(state),
                    contexts,
                    state["summary"],
                ),
            )
        ]
        while made < MAX_TOOL_CALLS:
            _check_deadline(state)
            try:
                reply = llm.tool_turn(
                    system,
                    transcript,
                    TOOL_SPECS,
                    max_tokens=TOOL_MAX_TOKENS,
                    temperature=0.0,
                )
            except LLMError as exc:
                logger.warning(
                    "chat tool turn failed, answering with current posts",
                    thread_id=state["thread_id"],
                    error=str(exc),
                )
                break
            if not reply.tool_requests:
                break
            transcript.append(
                TurnMessage(
                    role="assistant", text=reply.text, tool_calls=reply.tool_requests
                )
            )
            for request in reply.tool_requests:
                if made >= MAX_TOOL_CALLS:
                    break
                result_text, hits = _run_tool(request, post_index, reranker)
                transcript.append(
                    TurnMessage(
                        role="tool", text=result_text, tool_result_id=request.id
                    )
                )
                made += 1
                if hits:
                    posts = _merge_posts(posts, hits)
        logger.info(
            "chat tools done",
            thread_id=state["thread_id"],
            tool_calls=made,
            posts=len(posts),
        )
        result: dict[str, Any] = {"posts": posts, "tool_calls_made": made}
        if posts != initial_posts:
            result["judge_relevant"] = None
        return result

    return tool_loop


def _make_answer_node(llm: LLMProvider, max_context_chars: int):
    def answer(state: ChatState) -> dict[str, Any]:
        _check_deadline(state)
        writer = get_stream_writer()
        posts = _budget_posts(state["posts"], max_context_chars)
        judge_rejected = (
            state["judge_relevant"] is False
            and len(state["posts"]) == state["judge_post_count"]
            and state["judge_post_count"] > 0
        )
        if not posts or judge_rejected:
            writer(NOT_FOUND_TEXT)
            writer({"cited_post_ids": []})
            return {"answer": NOT_FOUND_TEXT, "cited_post_ids": []}
        parts = list(
            llm.stream(
                CHAT_SYSTEM_PROMPT,
                chat_user_prompt(
                    state["query"],
                    _history_tuples(state),
                    _numbered(posts),
                    state["summary"],
                ),
                max_tokens=ANSWER_MAX_TOKENS,
                temperature=0.2,
            )
        )
        for delta in parts:
            writer(delta)
        answer_text = "".join(parts)
        cited = _cited_post_ids(answer_text, posts)
        writer({"cited_post_ids": cited})
        logger.info(
            "chat answered",
            thread_id=state["thread_id"],
            posts=len(posts),
            cited=len(cited),
            chars=len(answer_text),
        )
        return {"answer": answer_text, "cited_post_ids": cited}

    return answer


def build_chat_graph(
    dependencies: ChatDependencies,
) -> CompiledStateGraph[ChatState, Any, ChatState, ChatState]:
    llm = dependencies.llm
    post_index = dependencies.post_index
    reranker = dependencies.reranker

    def route_after_retrieve(state: ChatState) -> str:
        if not state["posts"] and state["retrieval_rounds"] < MAX_RETRIEVAL_ROUNDS:
            return "rewrite_query"
        thin = 0 < len(state["posts"]) <= state["top_k"] // 2
        if dependencies.judge_enabled and thin:
            return "judge_relevance"
        if state["posts"]:
            return "answer"
        return "tool_loop"

    def route_after_judge(state: ChatState) -> str:
        return "answer" if state["judge_relevant"] else "tool_loop"

    builder: StateGraph[ChatState, Any, ChatState, ChatState] = StateGraph(ChatState)
    builder.add_node("rewrite_query", _make_rewrite_node(llm))
    builder.add_node("retrieve", _make_retrieve_node(post_index, reranker))
    builder.add_node("judge_relevance", _make_judge_node(llm))
    builder.add_node(
        "tool_loop",
        _make_tool_loop_node(llm, post_index, reranker, dependencies.max_context_chars),
    )
    builder.add_node("answer", _make_answer_node(llm, dependencies.max_context_chars))
    builder.add_edge(START, "rewrite_query")
    builder.add_edge("rewrite_query", "retrieve")
    builder.add_conditional_edges(
        "retrieve",
        route_after_retrieve,
        {
            "rewrite_query": "rewrite_query",
            "judge_relevance": "judge_relevance",
            "tool_loop": "tool_loop",
            "answer": "answer",
        },
    )
    builder.add_conditional_edges(
        "judge_relevance",
        route_after_judge,
        {"tool_loop": "tool_loop", "answer": "answer"},
    )
    builder.add_edge("tool_loop", "answer")
    builder.add_edge("answer", END)
    return builder.compile()
