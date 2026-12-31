from datetime import UTC, datetime
from types import SimpleNamespace
from typing import Any

import pytest
from qdrant_client import QdrantClient, models

from app.platform.embedding.interfaces import EmbeddedText
from app.platform.vector.adapters.qdrant import QdrantPostIndex
from app.platform.vector.adapters.utils.point import to_point_id
from app.platform.vector.errors import VectorStoreError
from app.platform.vector.inputs import ChunkHit, PostIndexInput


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
    def __init__(
        self,
        *,
        fail_upsert: bool = False,
        fail_delete: bool = False,
        fail_query: bool = False,
        fail_retrieve: bool = False,
        fail_scroll: bool = False,
        search_results: list[str] | None = None,
        retrieve_results: list[Any] | None = None,
        search_payloads: list[dict[str, Any]] | None = None,
        scroll_payloads: list[dict[str, Any]] | None = None,
    ) -> None:
        self.upserts: list[dict[str, Any]] = []
        self.deletes: list[dict[str, Any]] = []
        self.queries: list[dict[str, Any]] = []
        self.retrieves: list[dict[str, Any]] = []
        self.scrolls: list[dict[str, Any]] = []
        self.closed = False
        self._fail_upsert = fail_upsert
        self._fail_delete = fail_delete
        self._fail_query = fail_query
        self._fail_retrieve = fail_retrieve
        self._fail_scroll = fail_scroll
        self._search_results = search_results or []
        self._retrieve_results = retrieve_results or []
        self._search_payloads = search_payloads
        self._scroll_payloads = scroll_payloads or []

    def collection_exists(self, _collection_name: str) -> bool:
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

    def retrieve(self, **kwargs: Any) -> Any:
        if self._fail_retrieve:
            raise RuntimeError("retrieve exploded")
        self.retrieves.append(kwargs)
        return self._retrieve_results

    def query_points(self, **kwargs: Any) -> Any:
        if self._fail_query:
            raise RuntimeError("query exploded")
        self.queries.append(kwargs)
        if self._search_payloads is not None:
            return SimpleNamespace(
                points=[
                    SimpleNamespace(payload=payload, score=0.75)
                    for payload in self._search_payloads
                ]
            )
        return SimpleNamespace(
            points=[
                SimpleNamespace(payload={"post_id": post_id}, score=0.75)
                for post_id in self._search_results
            ]
        )

    def scroll(self, **kwargs: Any) -> Any:
        if self._fail_scroll:
            raise RuntimeError("scroll exploded")
        self.scrolls.append(kwargs)
        return (
            [SimpleNamespace(payload=payload) for payload in self._scroll_payloads],
            None,
        )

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
    related_limit: int = 3,
    chunk_target_chars: int = 1000,
    chunk_max_per_post: int = 20,
    dense_score_threshold: float = 0.3,
) -> QdrantPostIndex:
    return QdrantPostIndex(
        client,
        embedder,
        collection="posts",
        vector_size=384,
        sparse_enabled=sparse_enabled,
        max_chars=max_chars,
        related_limit=related_limit,
        chunks_collection="posts_chunks",
        chunk_target_chars=chunk_target_chars,
        chunk_max_per_post=chunk_max_per_post,
        dense_score_threshold=dense_score_threshold,
    )


def test_ping_passes_only_when_the_collection_exists() -> None:
    client = QdrantClient(":memory:")
    index = _index(client, StubEmbedder())

    with pytest.raises(VectorStoreError, match="does not exist"):
        index.ping()

    index.ensure_collection()
    index.ping()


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


class _RaceLosingClient:
    def __init__(self) -> None:
        self.payload_indexes: list[dict[str, Any]] = []
        self._exists_calls = 0

    def collection_exists(self, _collection_name: str) -> bool:
        self._exists_calls += 1
        return self._exists_calls > 1

    def create_collection(self, **kwargs: Any) -> None:
        raise RuntimeError("collection already exists")

    def get_collection(self, _collection_name: str) -> Any:
        return SimpleNamespace(
            config=SimpleNamespace(
                params=SimpleNamespace(
                    vectors={
                        "dense": SimpleNamespace(
                            size=384, distance=models.Distance.COSINE
                        )
                    },
                    sparse_vectors={"sparse": object()},
                )
            )
        )

    def create_payload_index(self, **kwargs: Any) -> None:
        self.payload_indexes.append(kwargs)


def test_ensure_collection_tolerates_a_creation_race() -> None:
    client = _RaceLosingClient()
    index = _index(client, StubEmbedder())

    index.ensure_collection()

    fields = {
        (call["collection_name"], call["field_name"]) for call in client.payload_indexes
    }
    assert fields == {("posts", "created_at"), ("posts_chunks", "post_id")}


def test_ensure_collection_rejects_a_distance_mismatch() -> None:
    client = QdrantClient(":memory:")
    client.create_collection(
        "posts",
        vectors_config={
            "dense": models.VectorParams(size=384, distance=models.Distance.DOT)
        },
        sparse_vectors_config={
            "sparse": models.SparseVectorParams(modifier=models.Modifier.IDF)
        },
    )
    index = _index(client, StubEmbedder())

    with pytest.raises(VectorStoreError, match="distance"):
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
    assert embedder.texts == ["My Title A summary Hello world", "My Title\nHello world"]


def test_index_post_caps_the_embedding_text() -> None:
    client = QdrantClient(":memory:")
    embedder = StubEmbedder()
    index = _index(client, embedder, max_chars=10)
    index.ensure_collection()

    index.index_post(_post())

    assert embedder.texts
    assert all(len(text) == 10 for text in embedder.texts)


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


def test_search_hybrid_query_maps_payload_post_ids() -> None:
    client = RecordingClient(search_results=["post-9", "post-7"])
    index = _index(client, StubEmbedder())

    assert index.search("rust", offset=2, limit=3) == ["post-9", "post-7"]

    call = client.queries[0]
    assert call["collection_name"] == "posts"
    assert call["limit"] == 3
    assert call["offset"] == 2
    assert call["with_payload"] == ["post_id"]
    assert call["query"].fusion == models.Fusion.RRF
    prefetches = call["prefetch"]
    assert [prefetch.using for prefetch in prefetches] == ["dense", "sparse"]
    assert [prefetch.limit for prefetch in prefetches] == [5, 5]
    assert prefetches[0].query == [0.25] * 384
    assert prefetches[1].query.indices == [1, 4]


def test_search_dense_only_query_skips_prefetch() -> None:
    client = RecordingClient(search_results=["post-3"])
    index = _index(client, StubEmbedder(sparse_enabled=False), sparse_enabled=False)

    assert index.search("rust", offset=0, limit=10) == ["post-3"]

    call = client.queries[0]
    assert call["query"] == [0.25] * 384
    assert call["using"] == "dense"
    assert "prefetch" not in call


def test_search_rejects_a_sparse_mismatch() -> None:
    index = _index(RecordingClient(), StubEmbedder(sparse_enabled=False))

    with pytest.raises(VectorStoreError, match="sparse"):
        index.search("rust", offset=0, limit=10)


def test_search_round_trips_through_an_in_memory_collection() -> None:
    client = QdrantClient(":memory:")
    index = _index(client, StubEmbedder())
    index.ensure_collection()
    index.index_post(_post())
    index.index_post(_post(post_id="post-2", title="Other"))

    assert set(index.search("rust", offset=0, limit=10)) == {"post-1", "post-2"}
    assert len(index.search("rust", offset=0, limit=1)) == 1


def test_related_hybrid_query_uses_retrieved_vectors_and_excludes_self() -> None:
    dense = [0.25] * 384
    client = RecordingClient(
        retrieve_results=[
            SimpleNamespace(
                vector={
                    "dense": dense,
                    "sparse": {"indices": [1, 4], "values": [1.0, 2.0]},
                }
            )
        ],
        search_results=["post-9"],
    )
    index = _index(client, StubEmbedder(), related_limit=2)

    assert index.related("post-1") == ["post-9"]

    retrieve_call = client.retrieves[0]
    assert retrieve_call["collection_name"] == "posts"
    assert retrieve_call["ids"] == [to_point_id("post-1")]
    assert retrieve_call["with_vectors"] is True

    call = client.queries[0]
    assert call["limit"] == 2
    assert call["offset"] == 0
    assert call["with_payload"] == ["post_id"]
    assert call["query_filter"].must_not[0].has_id == [to_point_id("post-1")]
    assert call["query"].fusion == models.Fusion.RRF
    prefetches = call["prefetch"]
    assert [prefetch.using for prefetch in prefetches] == ["dense", "sparse"]
    assert prefetches[0].query == dense
    assert prefetches[1].query.indices == [1, 4]
    assert prefetches[1].query.values == [1.0, 2.0]


def test_related_dense_only_query_skips_prefetch() -> None:
    dense = [0.25] * 384
    client = RecordingClient(
        retrieve_results=[SimpleNamespace(vector={"dense": dense})],
        search_results=["post-3"],
    )
    index = _index(
        client,
        StubEmbedder(sparse_enabled=False),
        sparse_enabled=False,
        related_limit=2,
    )

    assert index.related("post-1") == ["post-3"]

    call = client.queries[0]
    assert call["query"] == dense
    assert call["using"] == "dense"
    assert "prefetch" not in call
    assert call["query_filter"].must_not[0].has_id == [to_point_id("post-1")]


def test_related_returns_empty_when_post_is_not_indexed() -> None:
    client = RecordingClient(retrieve_results=[])
    index = _index(client, StubEmbedder())

    assert index.related("post-404") == []
    assert client.queries == []


def test_related_excludes_the_post_itself() -> None:
    client = QdrantClient(":memory:")
    index = _index(client, StubEmbedder())
    index.ensure_collection()
    index.index_post(_post())
    index.index_post(_post(post_id="post-2", title="Other"))
    index.index_post(_post(post_id="post-3", title="Third"))

    related = index.related("post-1")

    assert "post-1" not in related
    assert set(related) == {"post-2", "post-3"}


def test_related_limit_comes_from_configuration() -> None:
    client = QdrantClient(":memory:")
    index = _index(client, StubEmbedder(), related_limit=1)
    index.ensure_collection()
    index.index_post(_post())
    index.index_post(_post(post_id="post-2", title="Other"))
    index.index_post(_post(post_id="post-3", title="Third"))

    related = index.related("post-1")

    assert len(related) == 1
    assert related[0] != "post-1"


def test_store_failures_are_wrapped() -> None:
    failing_upsert = _index(RecordingClient(fail_upsert=True), StubEmbedder())
    failing_delete = _index(RecordingClient(fail_delete=True), StubEmbedder())
    failing_search = _index(RecordingClient(fail_query=True), StubEmbedder())

    with pytest.raises(VectorStoreError, match="failed to index post"):
        failing_upsert.index_post(_post())
    with pytest.raises(VectorStoreError, match="failed to delete post"):
        failing_delete.delete_post("post-1")
    with pytest.raises(VectorStoreError, match="failed to search posts"):
        failing_search.search("rust", offset=0, limit=10)

    failing_retrieve = _index(RecordingClient(fail_retrieve=True), StubEmbedder())
    with pytest.raises(VectorStoreError, match="failed to fetch related posts"):
        failing_retrieve.related("post-1")

    failing_related_query = _index(
        RecordingClient(
            fail_query=True,
            retrieve_results=[SimpleNamespace(vector={"dense": [0.25] * 384})],
        ),
        StubEmbedder(),
    )
    with pytest.raises(VectorStoreError, match="failed to fetch related posts"):
        failing_related_query.related("post-1")


def test_close_delegates_to_the_client() -> None:
    client = RecordingClient()
    index = _index(client, StubEmbedder())

    index.close()

    assert client.closed is True


def test_get_post_vector_returns_dense_and_tags() -> None:
    client = RecordingClient(
        retrieve_results=[
            SimpleNamespace(
                vector={"dense": [0.25] * 384},
                payload={"post_id": "post-1", "tags": ["rust", "python"]},
            )
        ]
    )
    index = _index(client, StubEmbedder())

    result = index.get_post_vector("post-1")

    assert result is not None
    assert result.dense == (0.25,) * 384
    assert result.tags == ("rust", "python")
    call = client.retrieves[0]
    assert call["collection_name"] == "posts"
    assert call["ids"] == [to_point_id("post-1")]
    assert call["with_vectors"] is True
    assert call["with_payload"] is True


def test_get_post_vector_returns_none_when_not_indexed() -> None:
    index = _index(RecordingClient(retrieve_results=[]), StubEmbedder())

    assert index.get_post_vector("post-404") is None


def test_get_post_vector_rejects_an_unusable_dense() -> None:
    for vector in ({"dense": [0.25] * 3}, {"sparse": {}}, None):
        index = _index(
            RecordingClient(
                retrieve_results=[SimpleNamespace(vector=vector, payload={})]
            ),
            StubEmbedder(),
        )

        with pytest.raises(VectorStoreError, match="no usable dense vector"):
            index.get_post_vector("post-1")


def test_get_post_vector_round_trips_through_an_in_memory_collection() -> None:
    client = QdrantClient(":memory:")
    index = _index(client, StubEmbedder())
    index.ensure_collection()
    index.index_post(_post())

    result = index.get_post_vector("post-1")

    assert result is not None
    assert result.dense == pytest.approx((384**-0.5,) * 384)
    assert result.tags == ("rust", "python")
    assert index.get_post_vector("post-404") is None


def test_get_post_vector_wraps_retrieve_failures() -> None:
    index = _index(RecordingClient(fail_retrieve=True), StubEmbedder())

    with pytest.raises(VectorStoreError, match="failed to fetch indexed post"):
        index.get_post_vector("post-1")


def test_feed_candidates_filters_seen_and_recency() -> None:
    client = QdrantClient(":memory:")
    index = _index(client, StubEmbedder())
    index.ensure_collection()
    index.index_post(
        _post(post_id="post-old", created_at=datetime(2025, 1, 1, tzinfo=UTC))
    )
    index.index_post(_post(post_id="post-seen"))
    index.index_post(_post(post_id="post-fresh"))
    index.index_post(_post(post_id="post-fresh-2", tags=("go",)))

    candidates = index.feed_candidates(
        [0.25] * 384,
        exclude_post_ids=("post-seen",),
        created_after=datetime(2026, 1, 1, tzinfo=UTC),
        limit=10,
    )

    assert {candidate.post_id for candidate in candidates} == {
        "post-fresh",
        "post-fresh-2",
    }
    by_id = {candidate.post_id: candidate for candidate in candidates}
    assert by_id["post-fresh"].tags == ("rust", "python")
    assert by_id["post-fresh-2"].tags == ("go",)
    assert all(candidate.score == pytest.approx(1.0) for candidate in candidates)


def test_feed_candidates_includes_posts_indexed_without_created_at() -> None:
    client = QdrantClient(":memory:")
    index = _index(client, StubEmbedder())
    index.ensure_collection()
    index.index_post(_post(post_id="post-no-date", created_at=None))

    candidates = index.feed_candidates(
        [0.25] * 384,
        exclude_post_ids=(),
        created_after=datetime(2026, 1, 1, tzinfo=UTC),
        limit=10,
    )

    assert [candidate.post_id for candidate in candidates] == ["post-no-date"]


def test_feed_candidates_wraps_query_failures() -> None:
    index = _index(RecordingClient(fail_query=True), StubEmbedder())

    with pytest.raises(VectorStoreError, match="failed to fetch feed candidates"):
        index.feed_candidates(
            [0.25] * 384,
            exclude_post_ids=(),
            created_after=datetime(2026, 1, 1, tzinfo=UTC),
            limit=10,
        )


def test_ensure_collection_creates_the_chunks_collection() -> None:
    client = QdrantClient(":memory:")
    index = _index(client, StubEmbedder())

    index.ensure_collection()

    assert client.collection_exists("posts_chunks")
    params = client.get_collection("posts_chunks").config.params
    assert params is not None
    assert isinstance(params.vectors, dict)
    assert params.vectors["dense"].size == 384


def test_index_and_search_chunks_round_trip() -> None:
    client = QdrantClient(":memory:")
    index = _index(client, StubEmbedder(), chunk_target_chars=40)
    index.ensure_collection()
    index.index_post(
        _post(
            body=(
                "<h2>Alpha</h2><p>rust borrow checker details here</p>"
                "<h2>Beta</h2><p>second part follows now</p>"
            )
        )
    )

    stored = index.get_post_chunks("post-1")

    assert [(hit.heading, hit.chunk_index) for hit in stored] == [
        ("Alpha", 0),
        ("Beta", 1),
    ]
    assert stored[0].title == "My Title"
    assert stored[0].text == "rust borrow checker details here"

    hits = index.search_chunks("rust", limit=5)

    assert hits
    assert all(hit.post_id == "post-1" for hit in hits)


def test_reindex_replaces_stale_chunks() -> None:
    client = QdrantClient(":memory:")
    index = _index(client, StubEmbedder(), chunk_target_chars=30)
    index.ensure_collection()
    index.index_post(
        _post(body="<h2>Alpha</h2><p>first long part here now</p><p>second part</p>")
    )

    index.index_post(_post(body="<p>only</p>"))

    assert [hit.text for hit in index.get_post_chunks("post-1")] == ["only"]
    assert client.count("posts_chunks").count == 1


def test_delete_post_removes_chunks() -> None:
    client = QdrantClient(":memory:")
    index = _index(client, StubEmbedder())
    index.ensure_collection()
    index.index_post(_post())

    index.delete_post("post-1")

    assert client.count("posts_chunks").count == 0
    assert index.get_post_chunks("post-1") == []


def test_search_chunks_hybrid_shape_and_parsing() -> None:
    client = RecordingClient(
        search_payloads=[
            {
                "post_id": "post-9",
                "title": "Nine",
                "heading": "Intro",
                "text": "chunk text",
                "chunk_index": 2,
            },
            {"post_id": "post-x"},
        ]
    )
    index = _index(client, StubEmbedder())

    hits = index.search_chunks("rust", limit=5)

    assert hits == [
        ChunkHit(
            post_id="post-9",
            title="Nine",
            heading="Intro",
            text="chunk text",
            chunk_index=2,
            score=0.75,
        )
    ]
    call = client.queries[0]
    assert call["collection_name"] == "posts_chunks"
    assert call["limit"] == 5
    assert call["with_payload"] == [
        "post_id",
        "title",
        "heading",
        "text",
        "chunk_index",
    ]
    assert call["query"].fusion == models.Fusion.RRF
    prefetches = call["prefetch"]
    assert [prefetch.using for prefetch in prefetches] == ["dense", "sparse"]
    assert prefetches[0].score_threshold == 0.3


def test_search_chunks_dense_only_skips_prefetch() -> None:
    client = RecordingClient(search_payloads=[])
    index = _index(client, StubEmbedder(sparse_enabled=False), sparse_enabled=False)

    assert index.search_chunks("rust", limit=5) == []

    call = client.queries[0]
    assert call["collection_name"] == "posts_chunks"
    assert call["using"] == "dense"
    assert call["score_threshold"] == 0.3
    assert "prefetch" not in call


def test_search_chunks_rejects_a_sparse_mismatch() -> None:
    index = _index(RecordingClient(), StubEmbedder(sparse_enabled=False))

    with pytest.raises(VectorStoreError, match="sparse"):
        index.search_chunks("rust", limit=5)


def test_search_chunks_wraps_query_failures() -> None:
    index = _index(RecordingClient(fail_query=True), StubEmbedder())

    with pytest.raises(VectorStoreError, match="failed to search post chunks"):
        index.search_chunks("rust", limit=5)


def test_get_post_chunks_sorts_by_chunk_index() -> None:
    client = RecordingClient(
        scroll_payloads=[
            {
                "post_id": "post-1",
                "title": "T",
                "heading": "",
                "text": "third",
                "chunk_index": 2,
            },
            {
                "post_id": "post-1",
                "title": "T",
                "heading": "",
                "text": "first",
                "chunk_index": 0,
            },
            {
                "post_id": "post-1",
                "title": "T",
                "heading": "",
                "text": "second",
                "chunk_index": 1,
            },
        ]
    )
    index = _index(client, StubEmbedder())

    hits = index.get_post_chunks("post-1")

    assert [hit.text for hit in hits] == ["first", "second", "third"]
    call = client.scrolls[0]
    assert call["collection_name"] == "posts_chunks"
    assert call["scroll_filter"].must[0].match.value == "post-1"


def test_get_post_chunks_wraps_scroll_failures() -> None:
    index = _index(RecordingClient(fail_scroll=True), StubEmbedder())

    with pytest.raises(VectorStoreError, match="failed to fetch chunks for post"):
        index.get_post_chunks("post-1")
