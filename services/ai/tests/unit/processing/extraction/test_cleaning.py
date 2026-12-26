from app.processing.extraction.cleaning import normalize


def test_line_endings_normalize_to_lf() -> None:
    assert normalize(["a\r\nb", "c\rd", "x\u2028y", "p\u2029q"]) == "a\nb\nc\nd\nx\ny\np\nq"


def test_control_and_invisible_characters_are_dropped() -> None:
    assert normalize(["a\x00bc\x07d", "e\x7ff\x9fg\x85h"]) == "abcd\nefgh"
    assert normalize(["zero\u200bwidth\u200c\u200d\u2060gone"]) == "zerowidthgone"
    assert normalize(["\ufeffsoft\u00adhyphen"]) == "softhyphen"


def test_tabs_are_whitespace_not_deleted() -> None:
    assert normalize(["a\tb"]) == "a b"


def test_nbsp_becomes_a_space() -> None:
    assert normalize(["a\u00a0b"]) == "a b"


def test_hyphenated_breaks_rejoin_word_halves_only() -> None:
    assert normalize(["docu-", "ment"]) == "document"
    assert normalize(["docu-", " ment"]) == "docu-\nment"
    assert normalize(["well-", "known"]) == "wellknown"


def test_page_artifacts_die_only_as_whole_lines() -> None:
    assert normalize(["Page 2 of 4", "body"]) == "body"
    assert normalize(["page 3 of 5", "  - 12 -  ", "text"]) == "text"
    assert normalize(["-12", "text"]) == "-12\ntext"
    assert normalize(["see Page 3 of 10 in the appendix"]) == "see Page 3 of 10 in the appendix"


def test_a_bare_number_line_is_not_folio_shaped() -> None:
    assert normalize(["12", "text"]) == "12\ntext"


def test_whitespace_collapses_and_blank_runs_become_paragraph_breaks() -> None:
    assert normalize(["  spaced \t out  "]) == "spaced out"
    assert normalize(["a", "", "", "b"]) == "a\n\nb"


def test_ends_trim() -> None:
    assert normalize(["", "first", "", "last", ""]) == "first\n\nlast"


def test_repeated_lines_are_never_deduped() -> None:
    assert normalize(["same", "same"]) == "same\nsame"


def test_an_empty_body_normalizes_to_the_empty_string() -> None:
    assert normalize([]) == ""
    assert normalize([""]) == ""
