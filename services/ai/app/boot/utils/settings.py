from ...config.settings import Settings


def sparse_model(settings: Settings) -> str | None:
    return settings.embedding_sparse_model or None
