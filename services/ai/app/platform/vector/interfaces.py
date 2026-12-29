from collections.abc import Sequence
from datetime import datetime
from typing import Protocol

from .inputs import ChunkHit, FeedCandidate, IndexedPostVector, PostIndexInput


class PostIndex(Protocol):
    def ensure_collection(self) -> None: ...

    def index_post(self, post: PostIndexInput) -> None: ...

    def delete_post(self, post_id: str) -> None: ...

    def search(self, query: str, *, offset: int, limit: int) -> list[str]: ...

    def related(self, post_id: str) -> list[str]: ...

    def feed_candidates(
        self,
        dense: Sequence[float],
        *,
        exclude_post_ids: Sequence[str],
        created_after: datetime,
        limit: int,
    ) -> list[FeedCandidate]: ...

    def get_post_vector(self, post_id: str) -> IndexedPostVector | None: ...

    def search_chunks(self, query: str, *, limit: int) -> list[ChunkHit]: ...

    def get_post_chunks(self, post_id: str) -> list[ChunkHit]: ...

    def close(self) -> None: ...
