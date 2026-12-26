"""Transport only: versioned route declarations; controllers live in app.handlers."""

from .router import api_router

__all__ = ["api_router"]
