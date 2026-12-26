"""The config plane contract: absence is a normal answer, never an error."""

from typing import Protocol


class ConfigProvider(Protocol):
    """One interface, two planes, read once each at construction."""

    def get(self, key: str, default: str | None = None) -> str | None: ...


class AwsPlane(Protocol):
    """Fetch happens once, at the adapter's own construction; satisfied structurally."""

    def fetch(self) -> dict[str, str]: ...
