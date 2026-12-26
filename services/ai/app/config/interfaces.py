from typing import Protocol


class ConfigProvider(Protocol):
    def get(self, key: str, default: str | None = None) -> str | None: ...


class AwsPlane(Protocol):
    def fetch(self) -> dict[str, str]: ...
