import time

from fastapi import Request


def generation_deadline(http_request: Request) -> float:
    settings = getattr(http_request.app.state, "settings", None)
    timeout = getattr(settings, "bedrock_timeout_seconds", 60.0)
    return time.monotonic() + float(timeout) * 2
