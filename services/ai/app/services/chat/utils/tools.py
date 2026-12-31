import json
from typing import Any

import structlog

from ....platform.embedding.errors import EmbeddingError
from ....platform.llm.interfaces import ToolRequest, ToolSpec
from ....platform.rerank.interfaces import Reranker
from ....platform.vector.errors import VectorStoreError
from ....platform.vector.inputs import ChunkHit
from ....platform.vector.interfaces import PostIndex
from ..constants import (
    CHUNK_OVERFETCH_FACTOR,
    READ_POST_CHARS,
    TOOL_RESULT_CHARS,
)
from .posts import excerpt, rerank_hits, select_posts

logger = structlog.get_logger(__name__)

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


def format_tool_error(name: str, detail: str) -> str:
    return json.dumps({"error": f"{name} failed: {detail}"})


def clamp_limit(value: Any) -> int:
    try:
        limit = int(value)
    except (TypeError, ValueError):
        return 3
    return min(max(limit, 1), 5)


def text_arg(arguments: dict[str, Any], key: str) -> str:
    value = arguments.get(key)
    return value.strip() if isinstance(value, str) else ""


def format_tool_posts(hits: list[ChunkHit], *, limit: int) -> str:
    posts = select_posts(hits, top_k=limit)
    if not posts:
        return "(no matching posts)"
    blocks: list[str] = []
    for post in posts:
        excerpts = "\n".join(text[:TOOL_RESULT_CHARS] for text in post.excerpts)
        blocks.append(f"[{post.post_id}] {post.title}\n{excerpts}")
    return "\n\n".join(blocks)[:READ_POST_CHARS]


def run_tool(
    request: ToolRequest,
    post_index: PostIndex,
    reranker: Reranker | None,
) -> tuple[str, list[ChunkHit]]:
    try:
        if request.name == "search_posts":
            query = text_arg(request.arguments, "query")
            if not query:
                return format_tool_error(request.name, "query is required"), []
            limit = clamp_limit(request.arguments.get("limit"))
            hits = post_index.search_chunks(query, limit=limit * CHUNK_OVERFETCH_FACTOR)
            hits = rerank_hits(reranker, query, hits)
            return format_tool_posts(hits, limit=limit), hits
        if request.name == "related_posts":
            post_id = text_arg(request.arguments, "post_id")
            if not post_id:
                return format_tool_error(request.name, "post_id is required"), []
            limit = clamp_limit(request.arguments.get("limit"))
            hits: list[ChunkHit] = []
            for related_id in post_index.related(post_id)[:limit]:
                hits.extend(post_index.get_post_chunks(related_id)[:1])
            return format_tool_posts(hits, limit=limit), hits
        if request.name == "read_post":
            post_id = text_arg(request.arguments, "post_id")
            if not post_id:
                return format_tool_error(request.name, "post_id is required"), []
            chunks = post_index.get_post_chunks(post_id)
            if not chunks:
                return format_tool_error(request.name, "post not found"), []
            title = chunks[0].title or post_id
            text = "\n".join(excerpt(chunk) for chunk in chunks)[:READ_POST_CHARS]
            return f"[{post_id}] {title}\n{text}", chunks
        return format_tool_error(request.name, "unknown tool"), []
    except (EmbeddingError, VectorStoreError) as exc:
        logger.warning("chat tool failed", tool=request.name, error=str(exc))
        return format_tool_error(request.name, str(exc)), []
