import argparse
import sys
import time
from datetime import UTC, datetime, timedelta
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))

from eval_data import CASES, CORPUS

from app.boot.services import build_chat_service
from app.boot.state import BootState
from app.boot.wiring import (
    build_embedding_provider,
    build_llm,
    build_post_index,
    build_reranker,
)
from app.config.load import load
from app.platform.vector.inputs import PostIndexInput
from app.platform.vector.interfaces import PostIndex
from app.services.chat.inputs import ChatInput, HistoryTurn


def _smoke_cases() -> list[dict]:
    grounded = next(case for case in CASES if case["category"] == "grounded")
    follow_up = next(case for case in CASES if case.get("history"))
    gibberish = next(case for case in CASES if case["category"] == "gibberish")
    return [grounded, follow_up, gibberish]


def _retrieved(post_index: PostIndex, query: str) -> list[str]:
    try:
        hits = post_index.search_chunks(query, limit=15)
    except Exception:  # noqa: BLE001 - diagnostic only, never gates the run
        return []
    seen: list[str] = []
    for hit in hits:
        if hit.post_id not in seen:
            seen.append(hit.post_id)
    return seen


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--smoke", action="store_true")
    parser.add_argument("--no-reranker", action="store_true")
    parser.add_argument("--no-judge", action="store_true")
    args = parser.parse_args()

    flick, settings = load()
    updates: dict[str, object] = {}
    if args.no_reranker:
        updates["chat_rerank_enabled"] = False
    if args.no_judge:
        updates["chat_judge_enabled"] = False
    if updates:
        settings = settings.model_copy(update=updates)
    mode = "floci" if settings.aws_endpoint_url else "real"
    cases = _smoke_cases() if args.smoke else CASES

    state = BootState(flick=flick, settings=settings)
    state.llm = build_llm(settings)
    embedder = build_embedding_provider(settings)
    state.embedder = embedder
    post_index = build_post_index(settings, embedder)
    state.post_index = post_index
    plumbing_failures: list[str] = []
    citation_failures: list[str] = []
    grounded_total = grounded_cited = 0
    negative_total = negative_clean = 0
    try:
        post_index.ensure_collection()
        base = datetime(2026, 1, 1, tzinfo=UTC)
        for index, post in enumerate(CORPUS):
            post_index.index_post(
                PostIndexInput(
                    post_id=post["post_id"],
                    title=post["title"],
                    body=post["body"],
                    summary=post.get("summary", ""),
                    tags=tuple(post.get("tags", [])),
                    created_at=base + timedelta(days=index),
                )
            )
        state.reranker = build_reranker(settings)
        service = build_chat_service(settings, state)
        print(
            f"MODE={mode} cases={len(cases)} "
            f"rerank={'off' if args.no_reranker else 'on'} "
            f"judge={'off' if args.no_judge else 'on'}"
        )
        for case in cases:
            expected = list(case["expected_post_ids"])
            retrieved = _retrieved(post_index, case["query"])
            history = [
                HistoryTurn(role=role, content=content)
                for role, content in case.get("history", [])
            ]
            started = time.perf_counter()
            cited: list[str] = []
            plumbing_ok = True
            detail = ""
            try:
                result = service.answer(
                    ChatInput(query=case["query"], history=history, thread_id="eval")
                )
                cited = result.cited_post_ids
            except Exception as exc:  # noqa: BLE001 - isolate per-case failures
                plumbing_ok = False
                detail = f" error={type(exc).__name__}: {exc}"
            latency_ms = round((time.perf_counter() - started) * 1000)
            if case["category"] == "grounded":
                grounded_total += 1
                citation_ok = set(expected) <= set(cited)
                if citation_ok:
                    grounded_cited += 1
                else:
                    citation_failures.append(case["id"])
            else:
                negative_total += 1
                citation_ok = not cited
                if citation_ok:
                    negative_clean += 1
                else:
                    citation_failures.append(case["id"])
            if not plumbing_ok:
                plumbing_failures.append(case["id"])
            print(
                f"{case['id']} {case['category']} "
                f"plumbing={'ok' if plumbing_ok else 'FAIL'} "
                f"citations={'ok' if citation_ok else 'miss'} "
                f"expected={expected} cited={cited} retrieved={retrieved} "
                f"latency_ms={latency_ms}{detail}"
            )
    finally:
        for post in CORPUS:
            try:
                post_index.delete_post(post["post_id"])
            except Exception as exc:  # noqa: BLE001
                print(f"cleanup failed for {post['post_id']}: {exc}")
        post_index.close()

    print(
        f"SUMMARY mode={mode} plumbing_failures={len(plumbing_failures)} "
        f"{plumbing_failures} grounded_cited={grounded_cited}/{grounded_total} "
        f"negative_clean={negative_clean}/{negative_total} "
        f"citation_failures={citation_failures}"
    )
    if plumbing_failures:
        return 1
    if mode == "real" and citation_failures:
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
