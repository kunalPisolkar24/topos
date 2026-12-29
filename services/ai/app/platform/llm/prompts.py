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


CHAT_SYSTEM_PROMPT = (
    "You are the Topos blog assistant. Answer the user's question using ONLY "
    "the provided blog post excerpts, and cite the source of each claim with "
    "its bracketed number, e.g. [1]. Never invent facts that are not in the "
    "excerpts. If the excerpts do not answer the question, say that you could "
    "not find any relevant posts. Keep the answer concise and helpful."
)

REWRITE_QUERY_PROMPT = (
    "You are a search query rewriter. Rewrite the user's question into a "
    "short, self-contained search query: fix typos and spelling, expand "
    "vague wording into specific terms, and resolve pronouns or references "
    "using the conversation so far. Return ONLY the rewritten query text "
    "with no explanation, no quotes, and no punctuation at the end."
)

EXPAND_QUERY_PROMPT = (
    "You are a search query expander. The previous search found nothing "
    "useful. Rewrite the original question into a broader search query: "
    "add synonyms and related terms, drop overly specific wording, and keep "
    "the core topic. Return ONLY the rewritten query text with no "
    "explanation, no quotes, and no punctuation at the end."
)


def rewrite_query_user_prompt(
    query: str, history: list[tuple[str, str]], summary: str = ""
) -> str:
    parts: list[str] = []
    if summary:
        parts.append(f"Summary of earlier conversation:\n{summary}")
    if history:
        transcript = "\n".join(
            f"{role.capitalize()}: {content}" for role, content in history
        )
        parts.append(f"Conversation so far:\n{transcript}")
    parts.append(f"Question: {query}")
    return "\n\n".join(parts)


JUDGE_RELEVANCE_PROMPT = (
    "You are a retrieval relevance judge. Given a user's question and "
    "numbered blog post excerpts, decide whether the excerpts contain "
    "information that directly helps answer the question. Point to the "
    "excerpt that answers it. Return ONLY a raw JSON object: "
    '{"relevant": true or false, "evidence_post_index": the bracketed '
    "number of the excerpt that answers the question, or null}. "
    "No explanation, no markdown."
)


def judge_user_prompt(query: str, contexts: list[tuple[str, str]]) -> str:
    if contexts:
        excerpts = "\n\n".join(
            f"[{index}] {title}\n{body}"
            for index, (title, body) in enumerate(contexts, start=1)
        )
        return f"Question: {query}\n\nExcerpts:\n{excerpts}"
    return f"Question: {query}\n\nExcerpts: (none)"


TOOL_AGENT_PROMPT = (
    "You are the Topos blog assistant. You are given retrieved blog post "
    "excerpts and tools to search more posts. Call a tool only when the "
    "excerpts do not already answer what you need: use search_posts for "
    "other topics or wording, related_posts to expand on a known post, and "
    "read_post when an excerpt is truncated and you need the rest of a post. "
    "When you have enough information, reply with a short text saying so "
    "and make no tool calls."
)


def chat_user_prompt(
    query: str,
    history: list[tuple[str, str]],
    contexts: list[tuple[str, str]],
    summary: str = "",
) -> str:
    parts: list[str] = []
    if summary:
        parts.append(f"Summary of earlier conversation:\n{summary}")
    if history:
        transcript = "\n".join(
            f"{role.capitalize()}: {content}" for role, content in history
        )
        parts.append(f"Conversation so far:\n{transcript}")
    if contexts:
        excerpts = "\n\n".join(
            f"[{index}] {title}\n{body}"
            for index, (title, body) in enumerate(contexts, start=1)
        )
        parts.append(f"Relevant blog posts:\n{excerpts}")
    parts.append(f"Question: {query}")
    return "\n\n".join(parts)
