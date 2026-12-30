import pytest

from app.platform.observability.utils.constants import FLUSH_TIMEOUT_MILLIS
from app.platform.observability.utils.drain import drain


class FakeProvider:
    def __init__(self, order: list[str], *, fail: bool = False) -> None:
        self._order = order
        self._fail = fail
        self.timeout_millis: int | None = None

    def force_flush(self, timeout_millis: int = 0) -> bool:
        self.timeout_millis = timeout_millis
        self._order.append("flush")
        if self._fail:
            raise RuntimeError("flush died")
        return True


class FakeProcessor:
    def __init__(self, order: list[str]) -> None:
        self._order = order

    def shutdown(self) -> None:
        self._order.append("processor shutdown")


def test_drain_flushes_before_shutting_the_processor_down() -> None:
    order: list[str] = []
    provider = FakeProvider(order)

    drain(provider, FakeProcessor(order))

    assert order == ["flush", "processor shutdown"]
    assert provider.timeout_millis == FLUSH_TIMEOUT_MILLIS


def test_drain_without_a_processor_only_flushes() -> None:
    order: list[str] = []
    provider = FakeProvider(order)

    drain(provider)

    assert order == ["flush"]


def test_drain_shuts_the_processor_down_even_when_the_flush_dies() -> None:
    order: list[str] = []

    with pytest.raises(RuntimeError, match="flush died"):
        drain(FakeProvider(order, fail=True), FakeProcessor(order))

    assert order == ["flush", "processor shutdown"]
