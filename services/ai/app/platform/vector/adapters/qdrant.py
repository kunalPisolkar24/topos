from collections.abc import Sequence
from datetime import datetime
from typing import Any, cast
from uuid import UUID

from qdrant_client import QdrantClient, models

from ...embedding.interfaces import EmbeddingProvider
from ..errors import VectorStoreError
from ..inputs import FeedCandidate, IndexedPostVector, PostIndexInput
from ..utils.text import embedding_text
from .utils.errors import store_errors
from .utils.point import (
    DENSE_VECTOR,
    SPARSE_VECTOR,
    to_payload,
    to_point_id,
    to_vectors,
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
    ) -> None:
        self._client = client
        self._embedder = embedder
        self._collection = collection
        self._vector_size = vector_size
        self._sparse_enabled = sparse_enabled
        self._max_chars = max_chars
        self._related_limit = related_limit

    def ensure_collection(self) -> None:
        with store_errors(f"failed to ensure collection {self._collection!r}"):
            exists = self._client.collection_exists(self._collection)
            if exists:
                self._verify_collection()
                return
            self._client.create_collection(
                collection_name=self._collection,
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
            self._client.create_payload_index(
                collection_name=self._collection,
                field_name="created_at",
                field_schema=models.PayloadSchemaType.DATETIME,
            )

    def _verify_collection(self) -> None:
        info = self._client.get_collection(self._collection)
        params = info.config.params
        vectors = params.vectors
        sparse_vectors = params.sparse_vectors
        dense_params = vectors.get(DENSE_VECTOR) if isinstance(vectors, dict) else None
        if dense_params is None or dense_params.size != self._vector_size:
            raise VectorStoreError(
                f"collection {self._collection!r} dense vector size does not match "
                f"configured size {self._vector_size}"
            )
        has_sparse = (
            isinstance(sparse_vectors, dict) and SPARSE_VECTOR in sparse_vectors
        )
        if has_sparse != self._sparse_enabled:
            raise VectorStoreError(
                f"collection {self._collection!r} sparse configuration does not match "
                "the configured sparse embedding model"
            )

    def index_post(self, post: PostIndexInput) -> None:
        text = embedding_text(post, self._max_chars)
        embedded = self._embedder.embed_documents([text])[0]
        if self._sparse_enabled != (embedded.sparse is not None):
            raise VectorStoreError(
                "sparse embedding does not match the collection configuration"
            )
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

    def delete_post(self, post_id: str) -> None:
        with store_errors(f"failed to delete post {post_id!r}"):
            self._client.delete(
                collection_name=self._collection,
                points_selector=[to_point_id(post_id)],
            )

    def search(self, query: str, *, offset: int, limit: int) -> list[str]:
        embedded = self._embedder.embed_query(query)
        if self._sparse_enabled != (embedded.sparse is not None):
            raise VectorStoreError(
                "sparse embedding does not match the collection configuration"
            )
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
