from app.handlers.middlewares.auth import credential_matches

_KEY = "unit-test-key-000001"


def test_equal_keys_match() -> None:
    assert credential_matches(_KEY, _KEY) is True


def test_missing_candidate_is_a_mismatch() -> None:
    assert credential_matches(_KEY, None) is False


def test_tampered_candidate_is_a_mismatch() -> None:
    assert credential_matches(_KEY, _KEY + "x") is False
    assert credential_matches(_KEY, _KEY[:-1]) is False


def test_empty_and_whitespace_candidates_are_mismatches() -> None:
    assert credential_matches(_KEY, "") is False
    assert credential_matches(_KEY, f" {_KEY} ") is False


def test_non_ascii_candidate_degrades_to_a_mismatch() -> None:
    assert credential_matches(_KEY, "clé-café-âñde-0001") is False


def test_lone_surrogate_degrades_to_a_mismatch() -> None:
    assert credential_matches(_KEY, "\ud800") is False
