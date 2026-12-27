import pytest

from app.platform.llm.errors import LLMOutputError
from app.platform.llm.interfaces import Completion
from app.platform.llm.strategies.bedrock import BedrockStrategy

_MODEL = "global.anthropic.claude-haiku-5-5"


class StubAdapter:
    def __init__(self, completion: Completion) -> None:
        self._completion = completion
        self.calls: list[tuple[str, str, int, float]] = []

    def complete(
        self, system: str, user: str, *, max_tokens: int, temperature: float
    ) -> Completion:
        self.calls.append((system, user, max_tokens, temperature))
        return self._completion


def _strategy(text: str) -> tuple[BedrockStrategy, StubAdapter]:
    adapter = StubAdapter(
        Completion(text=text, stop_reason="end_turn", input_tokens=10, output_tokens=3)
    )
    return BedrockStrategy(adapter, model_id=_MODEL), adapter


def test_complete_delegates_to_adapter_and_returns_text() -> None:
    strategy, adapter = _strategy("hello world")

    text = strategy.complete("sys", "user", max_tokens=128, temperature=0.2)

    assert text == "hello world"
    assert adapter.calls == [("sys", "user", 128, 0.2)]


@pytest.mark.parametrize("text", ["", "  "])
def test_empty_output_maps_to_output_error(text: str) -> None:
    strategy, _ = _strategy(text)
    with pytest.raises(LLMOutputError):
        strategy.complete("sys", "user", max_tokens=128, temperature=0.2)
