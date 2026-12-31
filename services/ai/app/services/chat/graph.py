import json
from typing import Any

import structlog
from langgraph.config import get_stream_writer
from langgraph.graph import END, START, StateGraph
from langgraph.graph.state import CompiledStateGraph

from ...platform.llm.errors import LLMError
from ...platform.llm.interfaces import LLMProvider, TurnMessage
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
from ...platform.rerank.interfaces import Reranker
from ...platform.vector.interfaces import PostIndex
from .constants import (
    ANSWER_MAX_TOKENS,
    CHUNK_OVERFETCH_FACTOR,
    EXPAND_MAX_TOKENS,
    JUDGE_MAX_TOKENS,
    MAX_RETRIEVAL_ROUNDS,
    MAX_TOOL_CALLS,
    NOT_FOUND_TEXT,
    REWRITE_MAX_TOKENS,
    TOOL_MAX_TOKENS,
)
from .inputs import ChatDependencies, ChatState
from .utils.llm import check_deadline, complete_or_warn, history_tuples
from .utils.posts import (
    budget_posts,
    cited_post_ids,
    merge_posts,
    numbered,
    rerank_hits,
    select_posts,
)
from .utils.tools import TOOL_SPECS, run_tool

logger = structlog.get_logger(__name__)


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


def _make_rewrite_node(llm: LLMProvider):
    def rewrite_query(state: ChatState) -> dict[str, Any]:
        check_deadline(state)
        rounds = state["retrieval_rounds"]
        history = history_tuples(state)
        if rounds == 0 and not history and not state["summary"]:
            return {"rewritten_query": state["query"]}
        if rounds > 0:
            prompt = EXPAND_QUERY_PROMPT
            max_tokens = EXPAND_MAX_TOKENS
        else:
            prompt = REWRITE_QUERY_PROMPT
            max_tokens = REWRITE_MAX_TOKENS
        fallback = state["rewritten_query"] or state["query"]
        rewritten_raw = complete_or_warn(
            llm,
            prompt,
            rewrite_query_user_prompt(state["query"], history, state["summary"]),
            max_tokens=max_tokens,
            thread_id=state["thread_id"],
            warning="chat query rewrite failed",
        )
        if rewritten_raw is None:
            return {"rewritten_query": fallback}
        rewritten = rewritten_raw.strip()
        return {"rewritten_query": rewritten if rewritten else fallback}

    return rewrite_query


def _make_retrieve_node(post_index: PostIndex, reranker: Reranker | None):
    def retrieve(state: ChatState) -> dict[str, Any]:
        query = state["rewritten_query"] or state["query"]
        hits = post_index.search_chunks(
            query, limit=state["top_k"] * CHUNK_OVERFETCH_FACTOR
        )
        hits = rerank_hits(reranker, query, hits)
        posts = select_posts(hits, top_k=state["top_k"])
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


def _make_judge_node(llm: LLMProvider):
    def judge_relevance(state: ChatState) -> dict[str, Any]:
        check_deadline(state)
        posts = state["posts"]
        raw = complete_or_warn(
            llm,
            JUDGE_RELEVANCE_PROMPT,
            judge_user_prompt(state["query"], numbered(posts)),
            max_tokens=JUDGE_MAX_TOKENS,
            thread_id=state["thread_id"],
            warning="chat judge unavailable",
        )
        relevant = _parse_judge_verdict(raw, len(posts)) if raw is not None else None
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
        contexts = numbered(budget_posts(posts, max_context_chars))
        transcript: list[TurnMessage] = [
            TurnMessage(
                role="user",
                text=chat_user_prompt(
                    state["query"],
                    history_tuples(state),
                    contexts,
                    state["summary"],
                ),
            )
        ]
        while made < MAX_TOOL_CALLS:
            check_deadline(state)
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
                result_text, hits = run_tool(request, post_index, reranker)
                transcript.append(
                    TurnMessage(
                        role="tool", text=result_text, tool_result_id=request.id
                    )
                )
                made += 1
                if hits:
                    posts = merge_posts(posts, hits)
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
        check_deadline(state)
        writer = get_stream_writer()
        posts = budget_posts(state["posts"], max_context_chars)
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
                    history_tuples(state),
                    numbered(posts),
                    state["summary"],
                ),
                max_tokens=ANSWER_MAX_TOKENS,
                temperature=0.2,
            )
        )
        for delta in parts:
            writer(delta)
        answer_text = "".join(parts)
        cited = cited_post_ids(answer_text, posts)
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
