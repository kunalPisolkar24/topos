class LLMError(Exception):
    pass


class LLMUnavailableError(LLMError):
    pass


class LLMTimeoutError(LLMError):
    pass


class LLMRejectedError(LLMError):
    pass


class LLMOutputError(LLMError):
    pass


class ContentFilteredError(LLMError):
    pass
