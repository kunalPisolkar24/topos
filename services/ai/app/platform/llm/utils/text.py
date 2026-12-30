import re
from html.parser import HTMLParser

_HIDDEN_TAGS = ("script", "style", "iframe", "noscript")
_JSON_FENCE_RE = re.compile(r"```(?:json)?\s*(.+?)\s*```", re.DOTALL)


class _TextExtractor(HTMLParser):
    def __init__(self) -> None:
        super().__init__()
        self.parts: list[str] = []
        self._hidden = 0

    def handle_starttag(self, tag: str, attrs) -> None:
        if tag in _HIDDEN_TAGS:
            self._hidden += 1

    def handle_endtag(self, tag: str) -> None:
        if tag in _HIDDEN_TAGS and self._hidden:
            self._hidden -= 1

    def handle_data(self, data: str) -> None:
        if not self._hidden:
            self.parts.append(data)


def clean_html(html_text: str) -> str:
    if not html_text.strip():
        return ""
    extractor = _TextExtractor()
    extractor.feed(html_text)
    extractor.close()
    return " ".join(" ".join(extractor.parts).split())


def extract_json(raw: str) -> str:
    match = _JSON_FENCE_RE.search(raw)
    return match.group(1).strip() if match else raw.strip()
