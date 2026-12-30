from collections.abc import Sequence
from datetime import datetime
from typing import Any, cast
from uuid import UUID

from qdrant_client import QdrantClient, models

from ...embedding.interfaces import EmbeddedText, EmbeddingProvider
from ..errors import VectorStoreError
from ..inputs import (
    ChunkHit,
    FeedCandidate,
    IndexedPostVector,
    PostChunk,
    PostIndexInput,
)
from ..utils.chunk import split_post_chunks
from ..utils.text import embedding_text
from .utils.errors import store_errors
from .utils.point import (
    CHUNK_PAYLOAD_FIELDS,
    DENSE_VECTOR,
    SPARSE_VECTOR,
    to_chunk_payload,
    to_chunk_point_id,
    to_payload,
    to_point_id,
    to_vectors,
)


def _chunk_embedding_text(title: str, chunk: PostChunk) -> str:
    if chunk.heading:
        return f"{title}\n{chunk.heading}\n{chunk.text}"
    return f"{title}\n{chunk.text}"


def _chunk_hit(payload: dict[str, Any], score: float) -> ChunkHit | None:
    post_id = payload.get("post_id")
    text = payload.get("text")
    if post_id is None or not text:
        return None
    try:
        chunk_index = int(payload.get("chunk_index") or 0)
    except (TypeError, ValueError):
        chunk_index = 0
    return ChunkHit(
        post_id=str(post_id),
        title=str(payload.get("title") or ""),
        heading=str(payload.get("heading") or ""),
        text=str(text),
        chunk_index=chunk_index,
        score=score,
    )


class QdrantPostIndex:
    def __init__(
        self,
        client: QdrantClient,
        embedder: EmbeddingProvider,
        *,
        collection: str,
        vector_size: int,
        sparse_enabled: bool,
        max_chars: int,
        related_limit: int,
        chunks_collection: str | None = None,
        chunk_target_chars: int = 1000,
        chunk_max_per_post: int = 20,
        dense_score_threshold: float = 0.3,
    ) -> None:
        self._client = client
        self._embedder = embedder
        self._collection = collection
        self._chunks_collection = chunks_collection or f"{collection}_chunks"
        self._vector_size = vector_size
        self._sparse_enabled = sparse_enabled
        self._max_chars = max_chars
        self._related_limit = related_limit
        self._chunk_target_chars = chunk_target_chars
        self._chunk_max_per_post = chunk_max_per_post
        self._dense_score_threshold = dense_score_threshold

    def ping(self) -> None:
        with store_errors("failed to ping vector store"):
            if not self._client.collection_exists(self._collection):
                raise VectorStoreError(
                    f"collection {self._collection!r} does not exist"
                )

    def ensure_collection(self) -> None:
        with store_errors(
            f"failed to ensure collections {self._collection!r} "
            f"and {self._chunks_collection!r}"
        ):
            self._ensure_collection(self._collection, is_chunks=False)
            self._ensure_collection(self._chunks_collection, is_chunks=True)

    def _ensure_collection(self, name: str, *, is_chunks: bool) -> None:
        if self._client.collection_exists(name):
            self._verify_collection(name)
        else:
            try:
                self._client.create_collection(
                    collection_name=name,
                    vectors_config={
                        DENSE_VECTOR: models.VectorParams(
                            size=self._vector_size,
                            distance=models.Distance.COSINE,
                        )
                    },
                    sparse_vectors_config=(
                        {
                            SPARSE_VECTOR: models.SparseVectorParams(
                                modifier=models.Modifier.IDF
                            )
                        }
                        if self._sparse_enabled
                        else None
                    ),
                )
            except Exception:
                if not self._client.collection_exists(name):
                    raise
                self._verify_collection(name)
        self._ensure_payload_index(name, is_chunks=is_chunks)

    def _ensure_payload_index(self, name: str, *, is_chunks: bool) -> None:
        if is_chunks:
            field_name: str = "post_id"
            field_schema = models.PayloadSchemaType.KEYWORD
        else:
            field_name = "created_at"
            field_schema = models.PayloadSchemaType.DATETIME
        self._client.create_payload_index(
            collection_name=name,
            field_name=field_name,
            field_schema=field_schema,
        )

    def _verify_collection(self, name: str) -> None:
        info = self._client.get_collection(name)
        params = info.config.params
        vectors = params.vectors
        sparse_vectors = params.sparse_vectors
        dense_params = vectors.get(DENSE_VECTOR) if isinstance(vectors, dict) else None
        if dense_params is None or dense_params.size != self._vector_size:
            raise VectorStoreError(
                f"collection {name!r} dense vector size does not match "
                f"configured size {self._vector_size}"
            )
        if dense_params.distance != models.Distance.COSINE:
            raise VectorStoreError(
                f"collection {name!r} dense distance does not match "
                "the configured cosine distance"
            )
        has_sparse = (
            isinstance(sparse_vectors, dict) and SPARSE_VECTOR in sparse_vectors
        )
        if has_sparse != self._sparse_enabled:
            raise VectorStoreError(
                f"collection {name!r} sparse configuration does not match "
                "the configured sparse embedding model"
            )

    def _check_sparse(self, embedded: EmbeddedText) -> None:
        if self._sparse_enabled != (embedded.sparse is not None):
            raise VectorStoreError(
                "sparse embedding does not match the collection configuration"
            )

    def _delete_chunks(self, post_id: str) -> None:
        self._client.delete(
            collection_name=self._chunks_collection,
            points_selector=models.FilterSelector(
                filter=models.Filter(
                    must=[
                        models.FieldCondition(
                            key="post_id",
                            match=models.MatchValue(value=post_id),
                        )
                    ]
                )
            ),
        )

    def index_post(self, post: PostIndexInput) -> None:
        text = embedding_text(post, self._max_chars)
        embedded = self._embedder.embed_documents([text])[0]
        self._check_sparse(embedded)
        chunks = split_post_chunks(
            post.body,
            target_chars=self._chunk_target_chars,
            max_chunks=self._chunk_max_per_post,
        )
        embedded_chunks: list[EmbeddedText] = []
        if chunks:
            embedded_chunks = self._embedder.embed_documents(
                [
                    _chunk_embedding_text(post.title, chunk)[: self._max_chars]
                    for chunk in chunks
                ]
            )
            if len(embedded_chunks) != len(chunks):
                raise VectorStoreError(
                    "chunk embedding count does not match chunk count"
                )
            for item in embedded_chunks:
                self._check_sparse(item)
        with store_errors(f"failed to index post {post.post_id!r}"):
            self._client.upsert(
                collection_name=self._collection,
                points=[
                    models.PointStruct(
                        id=to_point_id(post.post_id),
                        vector=to_vectors(embedded),
                        payload=to_payload(post),
                    )
                ],
            )
            self._delete_chunks(post.post_id)
            if chunks:
                self._client.upsert(
                    collection_name=self._chunks_collection,
                    points=[
                        models.PointStruct(
                            id=to_chunk_point_id(post.post_id, index),
                            vector=to_vectors(item),
                            payload=to_chunk_payload(post, chunk, index),
                        )
                        for index, (chunk, item) in enumerate(
                            zip(chunks, embedded_chunks, strict=True)
                        )
                    ],
                )

    def delete_post(self, post_id: str) -> None:
        with store_errors(f"failed to delete post {post_id!r}"):
            self._client.delete(
                collection_name=self._collection,
                points_selector=[to_point_id(post_id)],
            )
            self._delete_chunks(post_id)

    def search(self, query: str, *, offset: int, limit: int) -> list[str]:
        embedded = self._embedder.embed_query(query)
        self._check_sparse(embedded)
        with store_errors("failed to search posts"):
            return self._query(
                embedded.dense, embedded.sparse, limit=limit, offset=offset
            )

    def related(self, post_id: str) -> list[str]:
        point_id = to_point_id(post_id)
        with store_errors(f"failed to fetch related posts for {post_id!r}"):
            points = self._client.retrieve(
                collection_name=self._collection,
                ids=[point_id],
                with_vectors=True,
            )
            if not points:
                return []
            vector = points[0].vector
            if not isinstance(vector, dict):
                return []
            sparse: Any = vector.get(SPARSE_VECTOR)
            if isinstance(sparse, dict):
                sparse = models.SparseVector(
                    indices=sparse["indices"], values=sparse["values"]
                )
            return self._query(
                vector.get(DENSE_VECTOR),
                sparse,
                limit=self._related_limit,
                exclude_id=point_id,
            )

    def feed_candidates(
        self,
        dense: Sequence[float],
        *,
        exclude_post_ids: Sequence[str],
        created_after: datetime,
        limit: int,
    ) -> list[FeedCandidate]:
        must_not: list[Any] = []
        if exclude_post_ids:
            must_not = [
                models.HasIdCondition(
                    has_id=[to_point_id(post_id) for post_id in exclude_post_ids]
                )
            ]
        query_filter = models.Filter(
            must=[
                models.FieldCondition(
                    key="created_at",
                    range=models.DatetimeRange(gte=created_after),
                )
            ],
            must_not=must_not,
        )
        with store_errors("failed to fetch feed candidates"):
            response = self._client.query_points(
                collection_name=self._collection,
                query=list(dense),
                using=DENSE_VECTOR,
                query_filter=query_filter,
                limit=limit,
                with_payload=["post_id", "tags"],
            )
        candidates: list[FeedCandidate] = []
        for point in response.points:
            payload = point.payload or {}
            post_id = payload.get("post_id")
            if post_id is None:
                continue
            candidates.append(
                FeedCandidate(
                    post_id=str(post_id),
                    tags=tuple(str(tag) for tag in payload.get("tags") or []),
                    score=float(point.score),
                )
            )
        return candidates

    def get_post_vector(self, post_id: str) -> IndexedPostVector | None:
        point_id = to_point_id(post_id)
        with store_errors(f"failed to fetch indexed post {post_id!r}"):
            points = self._client.retrieve(
                collection_name=self._collection,
                ids=[point_id],
                with_vectors=True,
                with_payload=True,
            )
            if not points:
                return None
            vector = points[0].vector
            dense = vector.get(DENSE_VECTOR) if isinstance(vector, dict) else None
            if (
                not isinstance(dense, list)
                or len(dense) != self._vector_size
                or not all(isinstance(component, (int, float)) for component in dense)
            ):
                raise VectorStoreError(
                    f"indexed post {post_id!r} has no usable dense vector"
                )
            payload = points[0].payload or {}
            tags = tuple(str(tag) for tag in payload.get("tags") or [])
        dense_values = cast(list[Any], dense)
        return IndexedPostVector(
            dense=tuple(float(component) for component in dense_values),
            tags=tags,
        )

    def search_chunks(self, query: str, *, limit: int) -> list[ChunkHit]:
        embedded = self._embedder.embed_query(query)
        self._check_sparse(embedded)
        with store_errors("failed to search post chunks"):
            if embedded.sparse is not None:
                response = self._client.query_points(
                    collection_name=self._chunks_collection,
                    prefetch=[
                        models.Prefetch(
                            query=embedded.dense,
                            using=DENSE_VECTOR,
                            limit=limit,
                            score_threshold=self._dense_score_threshold,
                        ),
                        models.Prefetch(
                            query=embedded.sparse,
                            using=SPARSE_VECTOR,
                            limit=limit,
                        ),
                    ],
                    query=models.FusionQuery(fusion=models.Fusion.RRF),
                    limit=limit,
                    with_payload=CHUNK_PAYLOAD_FIELDS,
                )
            else:
                response = self._client.query_points(
                    collection_name=self._chunks_collection,
                    query=embedded.dense,
                    using=DENSE_VECTOR,
                    score_threshold=self._dense_score_threshold,
                    limit=limit,
                    with_payload=CHUNK_PAYLOAD_FIELDS,
                )
        hits: list[ChunkHit] = []
        for point in response.points:
            hit = _chunk_hit(point.payload or {}, float(point.score))
            if hit is not None:
                hits.append(hit)
        return hits

    def get_post_chunks(self, post_id: str) -> list[ChunkHit]:
        hits: list[ChunkHit] = []
        offset: Any = None
        with store_errors(f"failed to fetch chunks for post {post_id!r}"):
            while True:
                records, next_offset = self._client.scroll(
                    collection_name=self._chunks_collection,
                    scroll_filter=models.Filter(
                        must=[
                            models.FieldCondition(
                                key="post_id",
                                match=models.MatchValue(value=post_id),
                            )
                        ]
                    ),
                    limit=256,
                    offset=offset,
                    with_payload=CHUNK_PAYLOAD_FIELDS,
                    with_vectors=False,
                )
                for record in records:
                    hit = _chunk_hit(record.payload or {}, 0.0)
                    if hit is not None:
                        hits.append(hit)
                if next_offset is None:
                    break
                offset = next_offset
        return sorted(hits, key=lambda hit: hit.chunk_index)

    def _query(
        self,
        dense_query: Any,
        sparse_query: Any,
        *,
        limit: int,
        offset: int = 0,
        exclude_id: UUID | None = None,
    ) -> list[str]:
        query_filter = None
        if exclude_id is not None:
            query_filter = models.Filter(
                must_not=[models.HasIdCondition(has_id=[exclude_id])]
            )
        if sparse_query is not None:
            response = self._client.query_points(
                collection_name=self._collection,
                prefetch=[
                    models.Prefetch(
                        query=dense_query,
                        using=DENSE_VECTOR,
                        limit=offset + limit,
                    ),
                    models.Prefetch(
                        query=sparse_query,
                        using=SPARSE_VECTOR,
                        limit=offset + limit,
                    ),
                ],
                query=models.FusionQuery(fusion=models.Fusion.RRF),
                query_filter=query_filter,
                limit=limit,
                offset=offset,
                with_payload=["post_id"],
            )
        else:
            response = self._client.query_points(
                collection_name=self._collection,
                query=dense_query,
                using=DENSE_VECTOR,
                query_filter=query_filter,
                limit=limit,
                offset=offset,
                with_payload=["post_id"],
            )
        return [
            str(point.payload["post_id"])
            for point in response.points
            if point.payload is not None and point.payload.get("post_id") is not None
        ]

    def close(self) -> None:
        self._client.close()
