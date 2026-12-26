from fastapi import FastAPI
from fastapi.testclient import TestClient

from app.api.v1.routes.extract import router as extract_router
from app.config import Settings
from app.middlewares import APIKeyMiddleware, RequestTelemetryMiddleware
from app.observability import NullObservability
from app.processing import (
    BuildExtractionServiceInput,
    BuildValidationServiceInput,
    DocumentExtractionService,
    DocumentProcessingService,
    ProcessingDependencies,
    build_default_extraction_service,
    build_default_service,
)
from tests.support.documents import positioned_pdf_bytes

from .conftest import KEY

_BUDGET_504 = {"detail": "the processing budget was exceeded"}


def _client_with(service: DocumentExtractionService) -> TestClient:
    throwaway = FastAPI()
    throwaway.add_middleware(RequestTelemetryMiddleware)
    throwaway.add_middleware(APIKeyMiddleware)
    throwaway.include_router(extract_router, prefix="/api/v1")
    throwaway.state.settings = Settings(api_key=KEY)
    throwaway.state.document_processing_service = DocumentProcessingService(
        ProcessingDependencies(
            validation=build_default_service(BuildValidationServiceInput()),
            extraction=service,
            observability=NullObservability(),
        )
    )
    throwaway.state.observability = NullObservability()
    return TestClient(throwaway)


def test_a_spent_budget_answers_the_generic_504() -> None:
    client = _client_with(
        build_default_extraction_service(BuildExtractionServiceInput(processing_budget_seconds=0.0))
    )
    book = positioned_pdf_bytes([[(400.0, f"page {index} line")] for index in range(3)])

    response = client.post(
        "/api/v1/extract", headers={"x-api-key": KEY}, files={"file": ("book.pdf", book, "application/pdf")}
    )

    assert response.status_code == 504
    assert response.json() == _BUDGET_504


def test_a_pinched_output_cap_truncates_and_flags_the_200() -> None:
    client = _client_with(
        build_default_extraction_service(BuildExtractionServiceInput(output_char_limit=4))
    )

    response = client.post(
        "/api/v1/extract", headers={"x-api-key": KEY}, files={"file": ("cap.txt", b"abcde", "text/plain")}
    )

    assert response.status_code == 200
    assert response.json() == {
        "filename": "cap.txt",
        "content_type": "text/plain",
        "text_length": 4,
        "text": "abcd",
        "truncated": True,
    }
