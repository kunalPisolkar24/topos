import os

from ..adapters.dotenv import DotEnvAdapter
from .interfaces import DictSource


class DevSource(DictSource):
    def __init__(self, dotenv: DotEnvAdapter) -> None:
        super().__init__({**dotenv.fetch(), **os.environ})
