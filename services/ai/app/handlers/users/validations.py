from ..utils.errors import invalid_input


def require_id(value: str, field: str) -> str:
    trimmed = value.strip()
    if not trimmed:
        raise invalid_input(ValueError(f"{field} must not be empty"))
    return trimmed
