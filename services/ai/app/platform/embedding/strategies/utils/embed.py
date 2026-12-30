from collections.abc import Callable

from ...adapters.interfaces import EmbeddingAdapter
from ...interfaces import EmbeddedText
from ...utils.validate import ensure_count


def embed_documents(
    adapter: EmbeddingAdapter,
    texts: list[str],
    validate_item: Callable[[EmbeddedText], None],
) -> list[EmbeddedText]:
    embedded = adapter.embed_documents(texts)
    ensure_count(texts, embedded)
    for item in embedded:
        validate_item(item)
    return embedded


def embed_query(
    adapter: EmbeddingAdapter,
    text: str,
    validate_item: Callable[[EmbeddedText], None],
) -> EmbeddedText:
    embedded = adapter.embed_query(text)
    validate_item(embedded)
    return embedded
