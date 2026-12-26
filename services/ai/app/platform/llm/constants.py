ALLOWED_TAGS = [
    "a",
    "b",
    "blockquote",
    "br",
    "code",
    "em",
    "h2",
    "h3",
    "h4",
    "hr",
    "i",
    "li",
    "ol",
    "p",
    "pre",
    "strong",
    "ul",
]
ALLOWED_ATTRIBUTES = {"a": ["href", "title"]}
ALLOWED_PROTOCOLS = ["http", "https", "mailto"]

EXPECTED_SECTIONS = {
    "QUICK": (2, 2),
    "STANDARD": (3, 4),
    "DEEP_DIVE": (5, 6),
}
DEFAULT_LENGTH = "STANDARD"
MAX_POST_ATTEMPTS = 2
MAX_TAG_ATTEMPTS = 2

AUDIENCE_GUIDANCE = {
    "BEGINNER": "written for beginners: explain jargon on first use, prefer concrete examples over abstractions.",
    "PRACTITIONER": "written for working practitioners: dense and practical, skip the basics.",
    "EXPERT": "written for experts: assume deep background, focus on trade-offs and edge cases.",
}

TONE_GUIDANCE = {
    "PROFESSIONAL": "professional yet accessible.",
    "CONVERSATIONAL": "conversational and direct, second person where natural.",
    "TECHNICAL": "precise and technical, exact terminology, no dumbing down.",
    "STORYTELLING": "narrative voice with concrete scenes and characters.",
    "WITTY": "dry wit, sharp sentences, no fluff.",
    "MINIMAL": "terse voice, short sentences, no filler.",
}

LENGTH_GUIDANCE = {
    "QUICK": "a compact post: engaging introduction, 2 short subsections (use <h2>), conclusion.",
    "STANDARD": "3-4 detailed subsections (use <h2>) between introduction and conclusion.",
    "DEEP_DIVE": "5-6 thorough subsections (use <h2>) with examples between introduction and conclusion.",
}

STRUCTURE_GUIDANCE = {
    "HOW_TO": "a how-to: setup, step-by-step walkthrough, common pitfalls.",
    "LISTICLE": "a listicle: why it matters, the key ideas, putting it together.",
    "TUTORIAL": "a tutorial: prerequisites, build it end to end, verify and debug.",
    "COMPARISON": "a comparison: each option in practice, then a verdict on which to pick.",
    "OPINION": "an opinion piece: the argument, the counterpoints, where this lands.",
    "CASE_STUDY": "a case study: starting point, what changed, results and takeaways.",
}
