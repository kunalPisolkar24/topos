from dataclasses import dataclass
from datetime import UTC, datetime


def _required_text(value: str, field: str) -> str:
    cleaned = value.strip()
    if not cleaned:
        raise ValueError(f"{field} must not be blank")
    return cleaned


def _normalized_tags(tags: tuple[str, ...]) -> tuple[str, ...]:
    seen: set[str] = set()
    normalized: list[str] = []
    for tag in tags:
        cleaned = tag.strip().lower()
        if cleaned and cleaned not in seen:
            seen.add(cleaned)
            normalized.append(cleaned)
    return tuple(normalized)


def _as_utc(value: datetime) -> datetime:
    if value.tzinfo is None:
        return value.replace(tzinfo=UTC)
    return value.astimezone(UTC)


@dataclass(frozen=True)
class IndexedPostVector:
    dense: tuple[float, ...]
    tags: tuple[str, ...]


@dataclass(frozen=True)
class FeedCandidate:
    post_id: str
    tags: tuple[str, ...]
    score: float


@dataclass(frozen=True)
class PostChunk:
    heading: str
    text: str


@dataclass(frozen=True)
class ChunkHit:
    post_id: str
    title: str
    heading: str
    text: str
    chunk_index: int
    score: float = 0.0


@dataclass(frozen=True)
class PostIndexInput:
    post_id: str
    title: str
    body: str
    summary: str = ""
    tags: tuple[str, ...] = ()
    created_at: datetime | None = None

    def __post_init__(self) -> None:
        object.__setattr__(self, "post_id", _required_text(self.post_id, "post_id"))
        object.__setattr__(self, "title", _required_text(self.title, "title"))
        object.__setattr__(self, "tags", _normalized_tags(self.tags))
        object.__setattr__(
            self,
            "created_at",
            _as_utc(self.created_at)
            if self.created_at is not None
            else datetime.now(UTC),
        )
