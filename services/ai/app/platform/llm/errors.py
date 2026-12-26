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


_REJECTED_CODES = {
    "AccessDeniedException",
    "ResourceNotFoundException",
    "ValidationException",
}
_CONTENT_FILTERED_STOPS = {"content_filtered", "guardrail_intervened"}


def client_error(code: str) -> LLMError:
    if code in _REJECTED_CODES:
        return LLMRejectedError(f"bedrock rejected the request ({code})")
    if code == "ModelTimeoutException":
        return LLMTimeoutError(f"bedrock model timed out ({code})")
    if code in ("ThrottlingException", "ServiceUnavailableException"):
        return LLMUnavailableError(f"bedrock unavailable ({code})")
    if code == "InternalServerException":
        return LLMUnavailableError(f"bedrock internal error ({code})")
    return LLMRejectedError(f"bedrock request failed ({code})")


def stop_reason_error(stop_reason: str) -> LLMError | None:
    if stop_reason in _CONTENT_FILTERED_STOPS:
        return ContentFilteredError(f"provider refused the prompt ({stop_reason})")
    if stop_reason == "max_tokens":
        return LLMOutputError("provider output truncated (max_tokens)")
    if stop_reason not in ("", "end_turn", "stop_sequence"):
        return LLMOutputError(f"unexpected stop reason ({stop_reason})")
    return None
