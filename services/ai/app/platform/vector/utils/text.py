from ...llm.utils.text import clean_html
from ..inputs import PostChunk, PostIndexInput


def embedding_text(post: PostIndexInput, max_chars: int) -> str:
    parts = (post.title, post.summary, clean_html(post.body))
    text = " ".join(part for part in parts if part)
    return text[:max_chars]


def chunk_embedding_text(title: str, chunk: PostChunk) -> str:
    if chunk.heading:
        return f"{title}\n{chunk.heading}\n{chunk.text}"
    return f"{title}\n{chunk.text}"
