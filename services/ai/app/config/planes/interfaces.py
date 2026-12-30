from typing import Protocol


class Source(Protocol):
    def get(self, key: str, default: str | None = None) -> str | None: ...


class Plane(Protocol):
    def fetch(self) -> dict[str, str]: ...


class DictSource:
    def __init__(self, values: dict[str, str]) -> None:
        self._values = values

    def get(self, key: str, default: str | None = None) -> str | None:
        return self._values.get(key, default)
