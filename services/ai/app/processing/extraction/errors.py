class ExtractionError(Exception):
    pass


class BudgetExhaustedError(ExtractionError):
    pass


class UnreadableDocumentError(ExtractionError):
    pass
