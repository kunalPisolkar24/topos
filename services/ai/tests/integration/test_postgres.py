from collections.abc import Iterator
from pathlib import Path
from typing import LiteralString, cast

import psycopg
import pytest
from docker.errors import DockerException
from testcontainers.community.postgres import PostgresContainer

from app.boot.wiring import build_postgres
from app.config.settings import Settings

MIGRATIONS_PATH = Path(__file__).resolve().parents[2] / "database" / "migrations"


@pytest.fixture(scope="module")
def postgres_url() -> Iterator[str]:
    container = PostgresContainer(
        "postgres:16-alpine",
        username="ai",
        password="local-dev-password-16-chars",
        dbname="ai_db",
        driver="psycopg",
    )
    try:
        container.start()
    except (DockerException, OSError, TimeoutError) as exc:
        pytest.skip(f"docker postgres unavailable: {exc}")
    try:
        yield container.get_connection_url()
    finally:
        container.stop()


def _apply(url: str, section: str) -> None:
    with psycopg.connect(
        url.replace("postgresql+psycopg://", "postgresql://", 1)
    ) as conn:
        for path in sorted(MIGRATIONS_PATH.glob("*.sql")):
            parts = path.read_text().split("-- migrate:down")
            up = parts[0].removeprefix("-- migrate:up").strip()
            down = parts[1].strip() if len(parts) > 1 else ""
            statement = up if section == "up" else down
            conn.execute(cast(LiteralString, statement))


def _settings(url: str) -> Settings:
    return Settings.model_validate(
        {
            "api_key": "a" * 20,
            "database_url": url.replace("postgresql+psycopg://", "postgresql://", 1),
        }
    )


def test_build_postgres_pings_a_migrated_postgres(postgres_url: str) -> None:
    _apply(postgres_url, "up")

    postgres = build_postgres(_settings(postgres_url))
    try:
        postgres.ping()
    finally:
        postgres.close()
