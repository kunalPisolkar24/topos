import re
from collections.abc import Sequence

_LINE_ENDING = re.compile(r"\r\n|[\r\u2028\u2029]")
_INVISIBLE = re.compile(r"[\x00-\x08\x0b-\x1f\x7f-\x9f\u200b-\u200d\u2060\ufeff\xad]")
_HYPHEN_BREAK = re.compile(r"(?<=\w)-\n(?=\w)")
_PAGE_LINE = re.compile(r"(?:page\s+\d+\s+of\s+\d+|-\s*\d+\s*-)", re.IGNORECASE)
_SPACE_RUN = re.compile(r"[ \t]+")
_BLANK_RUN = re.compile(r"\n{3,}")


def normalize(lines: Sequence[str]) -> str:
    text = _LINE_ENDING.sub("\n", "\n".join(lines))
    text = _INVISIBLE.sub("", text)
    text = text.replace("\xa0", " ")
    text = _HYPHEN_BREAK.sub("", text)
    text = "\n".join(line for line in text.split("\n") if not _is_page_line(line))
    text = "\n".join(_SPACE_RUN.sub(" ", line).strip() for line in text.split("\n"))
    return _BLANK_RUN.sub("\n\n", text).strip()


def _is_page_line(line: str) -> bool:
    return _PAGE_LINE.fullmatch(line.strip()) is not None
