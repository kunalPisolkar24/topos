from collections.abc import Iterator
from typing import Protocol

from .inputs import ChatEvent, ChatInput, ChatResult


class ChatService(Protocol):
    def answer(self, request: ChatInput) -> ChatResult: ...

    def stream_answer(self, request: ChatInput) -> Iterator[ChatEvent]: ...
