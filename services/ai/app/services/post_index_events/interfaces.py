from typing import Protocol

from ...platform.vector.inputs import PostIndexInput
from .inputs import PostIndexOutcome


class PostIndexEventService(Protocol):
    def index_post(self, event_id: str, post: PostIndexInput) -> PostIndexOutcome: ...

    def delete_post(self, event_id: str, post_id: str) -> PostIndexOutcome: ...

    def cleanup(self, batch_limit: int, retention_days: int) -> int: ...
