"""Typed admission verdicts; the route maps each onto HTTP."""


class DocumentValidationError(Exception):
    """Base of the admission verdicts."""


class UnsupportedTypeError(DocumentValidationError):
    """No strategy claimed the body; the detail names the sniffed MIME."""


class TooLargeError(DocumentValidationError):
    """Overstated a bound; the message names the limit for the 413 detail."""


class CorruptDocumentError(DocumentValidationError):
    """Recognized container that will not open; the 422 stays generic — nothing to brand."""
