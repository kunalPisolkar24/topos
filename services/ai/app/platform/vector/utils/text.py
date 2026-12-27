from ...llm.utils.text import clean_html
from ..inputs import PostIndexInput


def embedding_text(post: PostIndexInput, max_chars: int) -> str:
    parts = (post.title, post.summary, clean_html(post.body))
    text = " ".join(part for part in parts if part)
    return text[:max_chars]
