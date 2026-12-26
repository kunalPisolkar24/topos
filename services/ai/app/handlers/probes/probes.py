"""The canned probe bodies."""


def health() -> dict[str, str]:
    return {"status": "ok"}


def ready() -> dict[str, str]:
    return {"status": "ready"}
