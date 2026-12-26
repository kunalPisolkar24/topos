"""Boot-time composition and shutdown for the FastAPI app."""

from .lifecycle import lifespan

__all__ = ["lifespan"]
