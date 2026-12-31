import re

import structlog

from ....platform.rerank.errors import RerankError
from ....platform.rerank.interfaces import Reranker
from ....platform.vector.inputs import ChunkHit
from ..constants import MAX_CHUNKS_PER_POST, MAX_CITED_POSTS
from ..inputs import GroundedPost

logger = structlog.get_logger(__name__)

_CITATION_RE = re.compile(r"\[(\d+)\]")


def excerpt(hit: ChunkHit) -> str:
    if hit.heading:
        return f"{hit.heading}: {hit.text}"
    return hit.text


def select_posts(hits: list[ChunkHit], *, top_k: int) -> list[GroundedPost]:
    grouped: dict[str, GroundedPost] = {}
    for hit in hits:
        text = excerpt(hit)
        existing = grouped.get(hit.post_id)
        if existing is None:
            if len(grouped) >= top_k:
                continue
            grouped[hit.post_id] = GroundedPost(
                post_id=hit.post_id, title=hit.title, excerpts=(text,)
            )
        elif (
            text not in existing.excerpts
            and len(existing.excerpts) < MAX_CHUNKS_PER_POST
        ):
            grouped[hit.post_id] = GroundedPost(
                post_id=existing.post_id,
                title=existing.title,
                excerpts=(*existing.excerpts, text),
            )
    return list(grouped.values())


def merge_posts(
    existing: list[GroundedPost], hits: list[ChunkHit]
) -> list[GroundedPost]:
    merged: dict[str, GroundedPost] = {post.post_id: post for post in existing}
    order = [post.post_id for post in existing]
    for hit in hits:
        text = excerpt(hit)
        current = merged.get(hit.post_id)
        if current is None:
            merged[hit.post_id] = GroundedPost(
                post_id=hit.post_id, title=hit.title, excerpts=(text,)
            )
            order.append(hit.post_id)
        elif text not in current.excerpts:
            merged[hit.post_id] = GroundedPost(
                post_id=current.post_id,
                title=current.title,
                excerpts=(*current.excerpts, text),
            )
    return [merged[post_id] for post_id in order]


def budget_posts(posts: list[GroundedPost], budget: int) -> list[GroundedPost]:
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


def numbered(posts: list[GroundedPost]) -> list[tuple[str, str]]:
    return [(post.title, "\n".join(post.excerpts)) for post in posts]


def rerank_hits(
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


def cited_post_ids(answer: str, posts: list[GroundedPost]) -> list[str]:
    cited: list[str] = []
    for match in _CITATION_RE.finditer(answer):
        index = int(match.group(1)) - 1
        if 0 <= index < len(posts):
            post_id = posts[index].post_id
            if post_id not in cited and len(cited) < MAX_CITED_POSTS:
                cited.append(post_id)
    return cited
