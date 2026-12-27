from datetime import UTC, datetime
from typing import Any

import pytest
from qdrant_client import QdrantClient, models

from app.platform.embedding.interfaces import EmbeddedText
from app.platform.vector.adapters.qdrant import QdrantPostIndex
from app.platform.vector.adapters.utils.point import to_point_id
from app.platform.vector.errors import VectorStoreError
from app.platform.vector.inputs import PostIndexInput


class StubEmbedder:
    def __init__(self, *, sparse_enabled: bool = True) -> None:
        self.texts: list[str] = []
        self._sparse_enabled = sparse_enabled

    def embed_documents(self, texts: list[str]) -> list[EmbeddedText]:
        self.texts.extend(texts)
        return [
            EmbeddedText(
                dense=[0.25] * 384,
                sparse=(
                    models.SparseVector(indices=[1, 4], values=[1.0, 2.0])
                    if self._sparse_enabled
                    else None
                ),
            )
            for _ in texts
        ]

    def embed_query(self, text: str) -> EmbeddedText:
        return self.embed_documents([text])[0]


class DocumentEmbedder:
    def embed_documents(self, texts: list[str]) -> list[EmbeddedText]:
        return [
            EmbeddedText(
                dense=models.Document(text=text, model="BAAI/bge-small-en-v1.5"),
                sparse=models.Document(text=text, model="Qdrant/bm25"),
            )
            for text in texts
        ]

    def embed_query(self, text: str) -> EmbeddedText:
        return self.embed_documents([text])[0]


class RecordingClient:
    def __init__(self, *, fail_upsert: bool = False, fail_delete: bool = False) -> None:
        self.upserts: list[dict[str, Any]] = []
        self.deletes: list[dict[str, Any]] = []
        self.closed = False
        self._fail_upsert = fail_upsert
        self._fail_delete = fail_delete

    def collection_exists(self, collection_name: str) -> bool:
        return False

    def create_collection(self, **kwargs: Any) -> None:
        pass

    def create_payload_index(self, **kwargs: Any) -> None:
        pass

    def upsert(self, **kwargs: Any) -> None:
        if self._fail_upsert:
            raise RuntimeError("upsert exploded")
        self.upserts.append(kwargs)

    def delete(self, **kwargs: Any) -> None:
        if self._fail_delete:
            raise RuntimeError("delete exploded")
        self.deletes.append(kwargs)

    def close(self) -> None:
        self.closed = True


def _post(**overrides: object) -> PostIndexInput:
    fields: dict[str, Any] = {
        "post_id": "post-1",
        "title": "My Title",
        "body": "<p>Hello <b>world</b></p>",
        "summary": "A summary",
        "tags": ("rust", "python"),
        "created_at": datetime(2026, 1, 1, tzinfo=UTC),
    }
    fields.update(overrides)
    return PostIndexInput(**fields)


def _index(
    client: Any,
    embedder: Any,
    *,
    sparse_enabled: bool = True,
    max_chars: int = 8000,
) -> QdrantPostIndex:
    return QdrantPostIndex(
        client,
        embedder,
        collection="posts",
        vector_size=384,
        sparse_enabled=sparse_enabled,
        max_chars=max_chars,
    )


def test_ensure_collection_creates_dense_and_sparse_vectors() -> None:
    client = QdrantClient(":memory:")
    index = _index(client, StubEmbedder())

    index.ensure_collection()
    index.ensure_collection()

    info = client.get_collection("posts")
    params = info.config.params
    assert params is not None
    assert isinstance(params.vectors, dict)
    assert params.vectors["dense"].size == 384
    assert params.vectors["dense"].distance == models.Distance.COSINE
    assert isinstance(params.sparse_vectors, dict)
    assert params.sparse_vectors["sparse"].modifier == models.Modifier.IDF


def test_ensure_collection_rejects_a_size_mismatch() -> None:
    client = QdrantClient(":memory:")
    client.create_collection(
        "posts",
        vectors_config={
            "dense": models.VectorParams(size=128, distance=models.Distance.COSINE)
        },
    )
    index = _index(client, StubEmbedder())

    with pytest.raises(VectorStoreError, match="size"):
        index.ensure_collection()


def test_ensure_collection_rejects_a_sparse_mismatch() -> None:
    client = QdrantClient(":memory:")
    client.create_collection(
        "posts",
        vectors_config={
            "dense": models.VectorParams(size=384, distance=models.Distance.COSINE)
        },
    )
    index = _index(client, StubEmbedder())

    with pytest.raises(VectorStoreError, match="sparse"):
        index.ensure_collection()


def test_index_post_stores_a_minimal_payload() -> None:
    client = QdrantClient(":memory:")
    embedder = StubEmbedder()
    index = _index(client, embedder)
    index.ensure_collection()

    index.index_post(_post())

    record = client.retrieve("posts", ids=[to_point_id("post-1")], with_vectors=True)[0]
    assert record.payload == {
        "post_id": "post-1",
        "tags": ["rust", "python"],
        "created_at": "2026-01-01T00:00:00+00:00",
    }
    assert record.vector is not None
    assert set(record.vector) == {"dense", "sparse"}
    assert embedder.texts == ["My Title A summary Hello world"]


def test_index_post_caps_the_embedding_text() -> None:
    client = QdrantClient(":memory:")
    embedder = StubEmbedder()
    index = _index(client, embedder, max_chars=10)
    index.ensure_collection()

    index.index_post(_post())

    assert len(embedder.texts[0]) == 10


def test_index_post_is_idempotent() -> None:
    client = QdrantClient(":memory:")
    index = _index(client, StubEmbedder())
    index.ensure_collection()

    index.index_post(_post())
    index.index_post(_post(title="My Title Again"))

    assert client.count("posts").count == 1


def test_delete_post_removes_the_point_and_tolerates_missing() -> None:
    client = QdrantClient(":memory:")
    index = _index(client, StubEmbedder())
    index.ensure_collection()
    index.index_post(_post())

    index.delete_post("post-1")
    index.delete_post("post-1")

    assert client.count("posts").count == 0


def test_index_post_rejects_a_sparse_mismatch() -> None:
    client = QdrantClient(":memory:")
    index = _index(client, StubEmbedder(sparse_enabled=False))
    index.ensure_collection()

    with pytest.raises(VectorStoreError, match="sparse"):
        index.index_post(_post())


def test_index_post_passes_documents_through_unchanged() -> None:
    client = RecordingClient()
    index = _index(client, DocumentEmbedder())

    index.index_post(_post())

    point = client.upserts[0]["points"][0]
    assert isinstance(point.vector["dense"], models.Document)
    assert point.vector["dense"].model == "BAAI/bge-small-en-v1.5"
    assert isinstance(point.vector["sparse"], models.Document)
    assert point.vector["sparse"].model == "Qdrant/bm25"
    assert point.payload["post_id"] == "post-1"


def test_store_failures_are_wrapped() -> None:
    failing_upsert = _index(RecordingClient(fail_upsert=True), StubEmbedder())
    failing_delete = _index(RecordingClient(fail_delete=True), StubEmbedder())

    with pytest.raises(VectorStoreError, match="failed to index post"):
        failing_upsert.index_post(_post())
    with pytest.raises(VectorStoreError, match="failed to delete post"):
        failing_delete.delete_post("post-1")


def test_close_delegates_to_the_client() -> None:
    client = RecordingClient()
    index = _index(client, StubEmbedder())

    index.close()

    assert client.closed is True
