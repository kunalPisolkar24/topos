from .inputs import ChatInput, HistoryTurn


def require_query(request: ChatInput) -> str:
    query = request.query.strip()
    if not query:
        raise ValueError("query must not be blank")
    return query


def normalize_history(
    history: list[HistoryTurn], *, max_chars: int, max_turns: int
) -> tuple[str, list[HistoryTurn]]:
    summary = ""
    turns: list[HistoryTurn] = []
    for index, turn in enumerate(history):
        role = turn.role.strip()
        content = turn.content.strip()
        if role == "summary":
            if index != 0:
                raise ValueError("summary turn must be the first history entry")
            summary = content
            continue
        if role not in ("user", "assistant"):
            raise ValueError(f"unsupported history role: {role!r}")
        if content:
            turns.append(HistoryTurn(role=role, content=content))
    total_chars = sum(len(turn.content) for turn in turns)
    while turns and total_chars > max_chars:
        total_chars -= len(turns.pop(0).content)
    turns = turns[-max_turns:]
    return summary, turns
