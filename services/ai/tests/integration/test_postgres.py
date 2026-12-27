from collections.abc import Iterator
from pathlib import Path

import pytest
from docker.errors import DockerException
from sqlalchemy.engine import create_engine
from testcontainers.community.postgres import PostgresContainer

from app.boot.wiring import build_postgres
from app.config.settings import Settings
from app.platform.postgres.adapters.psycopg import PsycopgPostgres
from app.platform.postgres.errors import PostgresError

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
    engine = create_engine(url)
    try:
        with engine.begin() as conn:
            for path in sorted(MIGRATIONS_PATH.glob("*.sql")):
                parts = path.read_text().split("-- migrate:down")
                up = parts[0].removeprefix("-- migrate:up").strip()
                down = parts[1].strip() if len(parts) > 1 else ""
                conn.exec_driver_sql(up if section == "up" else down)
    finally:
        engine.dispose()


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


def test_migrating_down_removes_db_ping(postgres_url: str) -> None:
    _apply(postgres_url, "down")

    engine = create_engine(postgres_url, connect_args={"prepare_threshold": None})
    postgres = PsycopgPostgres(engine)
    try:
        with pytest.raises(PostgresError, match="failed to ping postgres"):
            postgres.ping()
    finally:
        postgres.close()
