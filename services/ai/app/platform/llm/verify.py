import re
from dataclasses import dataclass

_HEADING_RE = re.compile(r"<h2\b[^>]*>", re.IGNORECASE)
_FENCE_RE = re.compile(r"```")
_FORBIDDEN_TAGS_RE = re.compile(r"<(html|head|body|h1)[\s>]", re.IGNORECASE)

EXPECTED_SECTIONS = {
    "QUICK": (2, 2),
    "STANDARD": (3, 4),
    "DEEP_DIVE": (5, 6),
}
DEFAULT_LENGTH = "STANDARD"
MAX_POST_ATTEMPTS = 2
MAX_TAG_ATTEMPTS = 2


@dataclass(frozen=True)
class PostSpec:
    want_min: int
    want_max: int


def spec_for_length(length: str) -> PostSpec:
    low, high = EXPECTED_SECTIONS.get(length or "", EXPECTED_SECTIONS[DEFAULT_LENGTH])
    return PostSpec(want_min=low, want_max=high)


def verify_post(body: str, spec: PostSpec) -> list[str]:
    issues = []
    sections = len(_HEADING_RE.findall(body or ""))
    if not spec.want_min <= sections <= spec.want_max:
        issues.append(f"sections={sections} want {spec.want_min}-{spec.want_max}")
    if _FENCE_RE.search(body or ""):
        issues.append("markdown-fence-in-body")
    if _FORBIDDEN_TAGS_RE.search(body or ""):
        issues.append("forbidden-structural-tag")
    return issues


def repair_user_prompt(original: str, spec: PostSpec, issues: list[str]) -> str:
    if spec.want_min == spec.want_max:
        shape = f"exactly {spec.want_min} <h2> sections"
    else:
        shape = f"between {spec.want_min} and {spec.want_max} <h2> sections"
    problems = "".join(f"- {issue}\n" for issue in issues)
    return (
        f"{original}\n\n"
        "Your previous answer had these problems:\n"
        f"{problems}"
        f"Regenerate the post with {shape} (the introduction and the "
        "conclusion are plain paragraphs, not sections). Return the FULL "
        "post JSON again with the same keys."
    )
