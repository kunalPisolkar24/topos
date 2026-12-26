"""The metric attribution vocabularies; a value here lands in the inventory it feeds."""

from enum import StrEnum


class RejectionReason(StrEnum):
    TOO_LARGE = "too_large"
    UNSUPPORTED_TYPE = "unsupported_type"
    CORRUPT = "corrupt"
    MALFORMED = "malformed"


class ExtractionOutcome(StrEnum):
    OK = "ok"
    TRUNCATED = "truncated"
    TIMEOUT = "timeout"
    UNREADABLE = "unreadable"
