"""The typed extraction failure vocabulary; the route maps it onto HTTP."""


class ExtractionError(Exception):
    """Base of the extraction verdicts."""


class BudgetExhaustedError(ExtractionError):
    """504 stays generic: the wire cannot say which page."""


class UnreadableDocumentError(ExtractionError):
    """Content failing after admission; the 422 stays generic — nothing to brand."""
