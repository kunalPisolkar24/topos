from typing import Any, Protocol


class SSMClient(Protocol):
    def get_paginator(self, operation: str) -> Any: ...


class SecretsManagerClient(Protocol):
    def get_secret_value(self, *, SecretId: str) -> Any: ...
