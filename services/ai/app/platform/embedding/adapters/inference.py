from qdrant_client import models

from ..interfaces import EmbeddedText


class InferenceAdapter:
    def __init__(self, dense_model_name: str, sparse_model_name: str | None) -> None:
        self._dense_model = dense_model_name
        self._sparse_model = sparse_model_name

    def embed_documents(self, texts: list[str]) -> list[EmbeddedText]:
        return [self._one(text) for text in texts]

    def embed_query(self, text: str) -> EmbeddedText:
        return self._one(text)

    def _one(self, text: str) -> EmbeddedText:
        return EmbeddedText(
            dense=models.Document(text=text, model=self._dense_model),
            sparse=(
                models.Document(text=text, model=self._sparse_model)
                if self._sparse_model is not None
                else None
            ),
        )
