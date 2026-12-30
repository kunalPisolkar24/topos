import importlib.util
from pathlib import Path
from types import ModuleType

_PATH = Path(__file__).resolve().parents[2] / "scripts" / "eval_data.py"
_CATEGORIES = {"grounded", "gibberish", "out_of_scope"}
_ROLES = {"user", "assistant"}


def _load() -> ModuleType:
    spec = importlib.util.spec_from_file_location("eval_data", _PATH)
    assert spec is not None and spec.loader is not None
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def test_corpus_has_twenty_unique_posts() -> None:
    module = _load()
    ids = [post["post_id"] for post in module.CORPUS]
    assert len(ids) == 20
    assert len(set(ids)) == 20
    for post in module.CORPUS:
        assert post["title"].strip()
        assert post["body"].strip()


def test_cases_reference_corpus_posts_only() -> None:
    module = _load()
    corpus_ids = {post["post_id"] for post in module.CORPUS}
    case_ids = [case["id"] for case in module.CASES]
    assert len(case_ids) == len(set(case_ids))
    for case in module.CASES:
        assert case["category"] in _CATEGORIES
        assert set(case["expected_post_ids"]) <= corpus_ids
        if case["category"] == "grounded":
            assert case["expected_post_ids"]
        else:
            assert case["expected_post_ids"] == []
        for role, _content in case.get("history", []):
            assert role in _ROLES


def test_dataset_covers_history_and_negative_categories() -> None:
    module = _load()
    categories = {case["category"] for case in module.CASES}
    assert categories == _CATEGORIES
    assert any(case.get("history") for case in module.CASES)
