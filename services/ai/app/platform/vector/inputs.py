from dataclasses import dataclass
from datetime import UTC, datetime


@dataclass(frozen=True)
class PostIndexInput:
    post_id: str
    title: str
    body: str
    summary: str = ""
    tags: tuple[str, ...] = ()
    created_at: datetime | None = None

    def __post_init__(self) -> None:
        post_id = self.post_id.strip()
        if not post_id:
            raise ValueError("post_id must not be blank")
        object.__setattr__(self, "post_id", post_id)

        title = self.title.strip()
        if not title:
            raise ValueError("title must not be blank")
        object.__setattr__(self, "title", title)

        seen: set[str] = set()
        tags: list[str] = []
        for tag in self.tags:
            cleaned = tag.strip()
            if cleaned and cleaned not in seen:
                seen.add(cleaned)
                tags.append(cleaned)
        object.__setattr__(self, "tags", tuple(tags))

        if self.created_at is not None:
            if self.created_at.tzinfo is None:
                object.__setattr__(
                    self, "created_at", self.created_at.replace(tzinfo=UTC)
                )
            else:
                object.__setattr__(self, "created_at", self.created_at.astimezone(UTC))
