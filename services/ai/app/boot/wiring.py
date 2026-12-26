"""Resolve settings once and wire the processing pipeline from them."""

from ..config import ConfigFactory, Settings
from ..config.types import DeploymentEnvironment
from ..observability.interfaces import Observability
from ..processing import (
    BuildExtractionServiceInput,
    BuildValidationServiceInput,
    CleaningKnobs,
    DocumentProcessingService,
    ProcessingDependencies,
    build_default_extraction_service,
    build_default_service,
)


def resolve_settings(flick: DeploymentEnvironment) -> Settings:
    return Settings.from_provider(ConfigFactory.create(flick))


def build_processing(settings: Settings, obs: Observability) -> DocumentProcessingService:
    validation = build_default_service(
        BuildValidationServiceInput(
            max_pdf_pages=settings.max_pdf_pages,
            docx_max_uncompressed_bytes=settings.docx_max_uncompressed_bytes,
        )
    )
    extraction = build_default_extraction_service(
        BuildExtractionServiceInput(
            processing_budget_seconds=settings.processing_budget_seconds,
            output_char_limit=settings.output_char_limit,
            cleaning_knobs=CleaningKnobs(
                header_repetition_ratio=settings.header_repetition_ratio,
                repetition_min_pages=settings.repetition_min_pages,
                header_edge_zone_ratio=settings.header_edge_zone_ratio,
                edge_zone_ratio=settings.edge_zone_ratio,
                edge_tolerance_ratio=settings.edge_tolerance_ratio,
                folio_monotonic_ratio=settings.folio_monotonic_ratio,
            ),
        )
    )
    return DocumentProcessingService(
        ProcessingDependencies(validation=validation, extraction=extraction, observability=obs)
    )
