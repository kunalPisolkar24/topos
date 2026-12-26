"""Grouped construction inputs for the admitted pipeline."""

from dataclasses import dataclass

from ..observability.interfaces import Observability
from .extraction.interfaces import DocumentExtractor
from .validation.interfaces import DocumentValidator


@dataclass(frozen=True, slots=True)
class ProcessingDependencies:
    validation: DocumentValidator
    extraction: DocumentExtractor
    observability: Observability
