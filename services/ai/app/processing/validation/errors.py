class DocumentValidationError(Exception):
    pass


class UnsupportedTypeError(DocumentValidationError):
    pass


class TooLargeError(DocumentValidationError):
    pass


class CorruptDocumentError(DocumentValidationError):
    pass
