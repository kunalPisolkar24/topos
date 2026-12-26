"""The config plane realizations: dev (env over file) and prod (disjoint AWS planes)."""

import os

from .adapters.dotenv import DotEnvAdapter
from .errors import ConfigError
from .interfaces import AwsPlane


class _DictConfig:
    def __init__(self, plane: str, values: dict[str, str]) -> None:
        self._plane = plane
        self._values = values

    def get(self, key: str, default: str | None = None) -> str | None:
        return self._values.get(key, default)


class DevConfig(_DictConfig):
    """Env wins over the file: a container carries no file at all."""

    def __init__(self, dotenv: DotEnvAdapter) -> None:
        super().__init__("dev", {**dotenv.fetch(), **os.environ})


class ProdConfig(_DictConfig):
    """Planes are disjoint by seeding contract — a collision is operator error;
    keys seeded after boot stay invisible until restart."""

    def __init__(self, parameters: AwsPlane, secrets: AwsPlane) -> None:
        blob = secrets.fetch()
        ssm = parameters.fetch()
        overlap = {key.lower() for key in blob} & {key.lower() for key in ssm}
        if overlap:
            names = ", ".join(sorted(overlap))
            raise ConfigError(
                f'key(s) seeded on both planes: {names}; the secrets blob and the SSM prefix '
                "are disjoint by contract — remove the duplicates and re-apply "
                "(from the repo root: orbit apply --plane <floci|aws> document-parser-secrets)"
            )
        super().__init__("prod", {**blob, **ssm})
