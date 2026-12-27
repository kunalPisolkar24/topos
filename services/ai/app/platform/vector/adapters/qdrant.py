from qdrant_client import QdrantClient, models

from ...embedding.interfaces import EmbeddingProvider
from ..errors import VectorStoreError
from ..inputs import PostIndexInput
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
    ) -> None:
        self._client = client
        self._embedder = embedder
        self._collection = collection
        self._vector_size = vector_size
        self._sparse_enabled = sparse_enabled
        self._max_chars = max_chars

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
            if self._sparse_enabled:
                response = self._client.query_points(
                    collection_name=self._collection,
                    prefetch=[
                        models.Prefetch(
                            query=embedded.dense,
                            using=DENSE_VECTOR,
                            limit=offset + limit,
                        ),
                        models.Prefetch(
                            query=embedded.sparse,
                            using=SPARSE_VECTOR,
                            limit=offset + limit,
                        ),
                    ],
                    query=models.FusionQuery(fusion=models.Fusion.RRF),
                    limit=limit,
                    offset=offset,
                    with_payload=["post_id"],
                )
            else:
                response = self._client.query_points(
                    collection_name=self._collection,
                    query=embedded.dense,
                    using=DENSE_VECTOR,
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
