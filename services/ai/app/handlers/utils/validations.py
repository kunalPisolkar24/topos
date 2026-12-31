from .constants import MAX_IDEMPOTENCY_KEY_LENGTH
from .errors import invalid_input


def require_idempotency_key(value: str | None) -> str:
    event_id = (value or "").strip()
    if not event_id:
        raise invalid_input(ValueError("Idempotency-Key header is required"))
    if len(event_id) > MAX_IDEMPOTENCY_KEY_LENGTH:
        raise invalid_input(ValueError("Idempotency-Key header is too long"))
    return event_id
