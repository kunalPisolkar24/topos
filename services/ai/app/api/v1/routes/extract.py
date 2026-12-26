"""The extract route."""

from fastapi import APIRouter

from ....handlers.extract import extract as extract_controller
from ....handlers.extract.dtos import ExtractResponse

router = APIRouter()
router.add_api_route(
    "/extract", extract_controller, methods=["POST"], response_model=ExtractResponse
)
