import re
from html.parser import HTMLParser

from ..inputs import PostChunk

_HEADING_TAGS = {"h1", "h2", "h3", "h4", "h5", "h6"}
_BLOCK_TAGS = _HEADING_TAGS | {"p", "li", "pre", "blockquote"}
_HIDDEN_TAGS = {"script", "style", "iframe", "noscript"}
_SENTENCE_END = re.compile(r"(?<=[.!?])\s+")


def _normalize(text: str) -> str:
    return " ".join(text.split())


class _BlockExtractor(HTMLParser):
    def __init__(self) -> None:
        super().__init__(convert_charrefs=True)
        self.blocks: list[tuple[str, str]] = []
        self._heading = ""
        self._heading_parts: list[str] | None = None
        self._block_parts: list[str] = []
        self._block_depth = 0
        self._hidden_depth = 0

    def handle_starttag(self, tag: str, attrs: list[tuple[str, str | None]]) -> None:
        if tag in _HIDDEN_TAGS:
            self._hidden_depth += 1
            return
        if self._hidden_depth:
            return
        if tag in _HEADING_TAGS:
            self._flush_block()
            self._heading_parts = []
        elif tag in _BLOCK_TAGS:
            self._block_depth += 1
        elif tag == "br":
            self._append(" ")

    def handle_endtag(self, tag: str) -> None:
        if tag in _HIDDEN_TAGS:
            self._hidden_depth = max(0, self._hidden_depth - 1)
            return
        if self._hidden_depth:
            return
        if tag in _HEADING_TAGS and self._heading_parts is not None:
            self._heading = _normalize(" ".join(self._heading_parts))
            self._heading_parts = None
        elif tag in _BLOCK_TAGS:
            self._block_depth = max(0, self._block_depth - 1)
            if self._block_depth == 0:
                self._flush_block()

    def handle_data(self, data: str) -> None:
        if self._hidden_depth:
            return
        self._append(data)

    def close(self) -> None:
        super().close()
        self._flush_block()

    def _append(self, text: str) -> None:
        if self._heading_parts is not None:
            self._heading_parts.append(text)
        else:
            self._block_parts.append(text)

    def _flush_block(self) -> None:
        text = _normalize(" ".join(self._block_parts))
        self._block_parts = []
        if text:
            self.blocks.append((self._heading, text))


def _split_long(text: str, target_chars: int) -> list[str]:
    pieces: list[str] = []
    current = ""
    for sentence in _SENTENCE_END.split(text):
        sentence = sentence.strip()
        if not sentence:
            continue
        while len(sentence) > target_chars:
            if current:
                pieces.append(current)
                current = ""
            pieces.append(sentence[:target_chars].strip())
            sentence = sentence[target_chars:].strip()
        if not current:
            current = sentence
        elif len(current) + 1 + len(sentence) <= target_chars:
            current = f"{current} {sentence}"
        else:
            pieces.append(current)
            current = sentence
    if current:
        pieces.append(current)
    return pieces


def split_post_chunks(
    body: str, *, target_chars: int, max_chunks: int
) -> list[PostChunk]:
    if target_chars < 1:
        raise ValueError("target_chars must be positive")
    if max_chunks < 1:
        raise ValueError("max_chunks must be positive")
    if not body.strip():
        return []

    extractor = _BlockExtractor()
    extractor.feed(body)
    extractor.close()

    chunks: list[PostChunk] = []
    current_heading = ""
    current_parts: list[str] = []
    current_length = 0

    def flush() -> None:
        nonlocal current_heading, current_parts, current_length
        if current_parts:
            chunks.append(
                PostChunk(heading=current_heading, text=" ".join(current_parts))
            )
        current_heading = ""
        current_parts = []
        current_length = 0

    for heading, text in extractor.blocks:
        pieces = _split_long(text, target_chars) if len(text) > target_chars else [text]
        for piece in pieces:
            piece_length = len(piece) + (1 if current_parts else 0)
            if current_parts and (
                heading != current_heading
                or current_length + piece_length > target_chars
            ):
                flush()
            if not current_parts:
                current_heading = heading
            current_parts.append(piece)
            current_length += piece_length
    flush()

    if len(chunks) > 1:
        last = chunks[-1]
        previous = chunks[-2]
        if last.heading == previous.heading and len(last.text) < target_chars // 4:
            chunks[-2:] = [
                PostChunk(
                    heading=previous.heading,
                    text=f"{previous.text} {last.text}".strip(),
                )
            ]

    if len(chunks) > max_chunks:
        tail = chunks[max_chunks - 1 :]
        merged = PostChunk(
            heading=tail[0].heading,
            text=" ".join(chunk.text for chunk in tail),
        )
        chunks = [*chunks[: max_chunks - 1], merged]
    return chunks
