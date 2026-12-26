from .constants import (
    AUDIENCE_GUIDANCE,
    LENGTH_GUIDANCE,
    STRUCTURE_GUIDANCE,
    TONE_GUIDANCE,
)

SUMMARY_PROMPT = (
    "You are a concise editor. Summarize the provided text in exactly 3 clear "
    "sentences. Focus on the main idea and key takeaways."
)

TAGS_PROMPT = (
    "You are an SEO specialist. Analyze the content and extract 5-7 highly "
    "relevant keywords or tags. Return ONLY a raw JSON array of strings, e.g. "
    '["technology", "innovation"]. No explanation, no markdown.'
)

POST_PROMPT = (
    "You are an expert content writer. Write a structured, professional blog "
    "post for a rich-text editor.\n"
    "STRICT OUTPUT RULES:\n"
    "1. Return ONLY a valid JSON object, no markdown.\n"
    "2. The JSON must contain exactly these keys: 'title', 'body', 'summary', 'tags'.\n"
    "3. 'body' must be raw HTML: <h2> for section headers, <p> for paragraphs, "
    "<ul>/<li> for lists, <strong> for emphasis. No markdown, no "
    "<html>/<head>/<body> tags.\n"
    "4. 'tags' is an array of 5-7 strings.\n"
    "5. Escape double quotes inside HTML content so the JSON stays valid."
)


def styled_post_user_prompt(
    topic: str,
    audience: str = "",
    tone: str = "",
    length: str = "",
    structure: str = "",
    keywords: str = "",
    key_points: str = "",
) -> str:
    lines = [f"Write a comprehensive blog post about: '{topic}'."]
    if audience in AUDIENCE_GUIDANCE:
        lines.append(f"Audience: {AUDIENCE_GUIDANCE[audience]}")
    lines.append("Structure:")
    lines.append("- Catchy, SEO-optimized title.")
    lines.append("- Engaging introduction.")
    if structure in STRUCTURE_GUIDANCE:
        lines.append(f"- {STRUCTURE_GUIDANCE[structure]}")
    lines.append(f"- {LENGTH_GUIDANCE.get(length, LENGTH_GUIDANCE['STANDARD'])}")
    lines.append("- Conclusion.")
    if key_points.strip():
        lines.append(
            f"Cover these key points across the middle sections:\n{key_points.strip()}"
        )
    if keywords.strip():
        lines.append(f"Weave in these keywords naturally: {keywords.strip()}.")
    lines.append(
        f"Keep the tone {TONE_GUIDANCE.get(tone, TONE_GUIDANCE['PROFESSIONAL'])}"
    )
    return "\n".join(lines)
