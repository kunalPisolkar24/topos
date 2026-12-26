"""The extract controller: bound, delegate, shape."""

from fastapi import Request

from .body import file_part_bytes, read_bounded, too_large_body
from .dtos import ExtractResponse
from .mapper import to_extract_response
from .verdicts import process


async def extract(request: Request) -> ExtractResponse:
    bound = request.app.state.settings.upload_limit_bytes
    body = await read_bounded(request, bound)
    if len(body) > bound:
        raise too_large_body(bound)

    file_part = await file_part_bytes(request, body, bound)
    outcome = process(request.app.state.document_processing_service, file_part.data)
    return to_extract_response(outcome, file_part.filename)
