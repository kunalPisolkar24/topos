"""The dotenv plane reader: one in-memory parse, nothing ever written to os.environ."""

import os
from pathlib import Path

import structlog
from dotenv import dotenv_values

from ..errors import DotEnvError
from .constants import DOTENV_FETCH_FIX, DOTENV_PATH_VAR

logger = structlog.get_logger(__name__)

# Anchored to the package, never the CWD, so uvicorn and pytest find the same plane.
_DEFAULT_DOTENV_PATH = Path(__file__).resolve().parents[3] / "infra" / "environments" / ".env"


class DotEnvAdapter:
    """A missing explicit path fails loudly; the absent default is an empty plane."""

    def __init__(self, path: str | Path | None = None) -> None:
        explicit: str | None = str(path) if path is not None else None
        if explicit is None:
            explicit = os.environ.get(DOTENV_PATH_VAR, "").strip() or None
        self._explicit = explicit is not None
        self._path = Path(explicit) if explicit is not None else _DEFAULT_DOTENV_PATH
        self._values = self._parse()

    def fetch(self) -> dict[str, str]:
        return dict(self._values)

    def get(self, key: str, default: str | None = None) -> str | None:
        return self._values.get(key, default)

    def _parse(self) -> dict[str, str]:
        if not self._path.is_file():
            if self._explicit:
                raise DotEnvError(
                    f'could not read the dotenv plane "{self._path}": '
                    f"missing or not a file; {DOTENV_FETCH_FIX}"
                )
            logger.info(
                "no dev dotenv plane; values come from the process environment",
                path=str(self._path),
            )
            return {}
        try:
            parsed = dotenv_values(self._path)
        except (OSError, ValueError) as error:
            raise DotEnvError(
                f'could not read the dotenv plane "{self._path}": {error}; {DOTENV_FETCH_FIX}'
            ) from error
        return {key: value for key, value in parsed.items() if value is not None}
