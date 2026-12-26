from collections.abc import Iterator

import pytest
from fastapi.testclient import TestClient

KEY = "integration-test-key-001"


@pytest.fixture(scope="module", autouse=True)
def _boot_env() -> Iterator[None]:
    patch = pytest.MonkeyPatch()
    patch.setenv("ENV_TYPE", "dev")
    patch.setenv("API_KEY", KEY)
    patch.setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")
    yield
    patch.undo()


@pytest.fixture(scope="module")
def client() -> Iterator[TestClient]:
    from app.main import app as production_app

    with TestClient(production_app) as test_client:
        yield test_client
