"""HTTP-edge guard constants."""

API_KEY_HEADER = "x-api-key"
REJECT_DETAIL = "invalid or missing API key"
PROTECTED_PATHS = frozenset({"/api/v1/extract"})
